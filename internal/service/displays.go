package service

import (
	"cmp"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"geotiff-viewer/internal/domain"
)

var (
	// ErrNoBand means that the image has no band with this number.
	ErrNoBand = errors.New("the image has no such band")
	// ErrNotOnMap means that an image that cannot be placed has no displays.
	ErrNotOnMap = errors.New("the image is not on the map")
)

const (
	// maxDisplays is the most displays of one image on the disk.
	maxDisplays = 10
	// usedStep is how old the time of the last use of a display can be.
	usedStep = time.Minute
	// removedPrefix starts the name of a display folder that is being removed.
	removedPrefix = "old-"
)

// BandNumbers returns the numbers of one band of an image. The first call for a
// band calculates them.
func (s *Service) BandNumbers(ctx context.Context, img domain.Image, band int) (domain.BandNumbers, error) {
	if band < 1 || band > img.BandCount {
		return domain.BandNumbers{}, ErrNoBand
	}
	dir := s.imageDir(img.ID)
	// Saved numbers need no calculation, so they wait for nothing.
	if saved, ok, err := s.renderer.SavedBandNumbers(dir, band); ok || err != nil {
		return saved, err
	}
	// The lock makes a second request for the band wait for the saved numbers.
	// Other bands do not wait. It is not the lock of the image, so that the map
	// does not wait. The place limits how many commands run.
	lock := s.lock("bands/" + img.ID + "/" + strconv.Itoa(band))
	if err := take(ctx, lock); err != nil {
		return domain.BandNumbers{}, err
	}
	defer func() { <-lock }()
	// Another request can have saved them while this one waited.
	if saved, ok, err := s.renderer.SavedBandNumbers(dir, band); ok || err != nil {
		return saved, err
	}
	if err := take(ctx, s.jobs); err != nil {
		return domain.BandNumbers{}, err
	}
	defer func() { <-s.jobs }()
	return s.renderer.BandNumbers(ctx, filepath.Join(dir, originalFile), dir, band)
}

// Classes returns the ramp display d, which has no limits, with those of c.
// Quantiles read the small version of the band.
func (s *Service) Classes(ctx context.Context, img domain.Image, d domain.Display,
	c domain.ClassRequest) (domain.Display, error) {
	if d.Type != domain.DisplayRamp || len(d.Limits) > 0 {
		return d, domain.ErrDisplay
	}
	if err := cmp.Or(c.Check(), checkDisplay(img, d)); err != nil {
		return d, err
	}
	var values []float64
	if c.Mode == domain.ClassesQuantile {
		if err := take(ctx, s.jobs); err != nil {
			return d, err
		}
		defer func() { <-s.jobs }()
		dir := s.imageDir(img.ID)
		var err error
		values, err = s.renderer.BandValues(ctx, filepath.Join(dir, originalFile), dir, d.Bands[0])
		if err != nil {
			return d, err
		}
	}
	return d.InClasses(c, values), nil
}

// Display makes the files of a display of an image, unless they are there.
func (s *Service) Display(ctx context.Context, img domain.Image, d domain.Display) error {
	if err := checkDisplay(img, d); err != nil {
		return err
	}
	p, err := s.Map(ctx, img)
	if err != nil {
		return err
	}
	if !p.Placed {
		return ErrNotOnMap
	}
	return s.prepareDisplay(ctx, img, d)
}

// DisplayTile is Tile for a display of an image. It makes a display whose files
// are not there.
func (s *Service) DisplayTile(ctx context.Context, img domain.Image, d domain.Display, z, x, y int) ([]byte, error) {
	if err := checkDisplay(img, d); err != nil {
		return nil, err
	}
	p, err := s.tilePlacement(ctx, img, z, x, y)
	if err != nil {
		return nil, err
	}
	for again := false; ; again = true {
		// It gives its place back before the tile takes one.
		if err := s.prepareDisplay(ctx, img, d); err != nil {
			return nil, err
		}
		data, err := s.makeTile(ctx, func(dst string) error {
			return s.renderer.DisplayTile(ctx, s.imageDir(img.ID), p, d, z, x, y, dst)
		})
		if err == nil || again {
			return data, err
		}
		// Another display can push this one out while its tile is made.
		if _, statErr := os.Stat(s.displayDir(img, d)); !errors.Is(statErr, os.ErrNotExist) {
			return nil, err
		}
	}
}

// checkDisplay is domain.Display.Check for the record of an image, which has
// only the number of bands.
func checkDisplay(img domain.Image, d domain.Display) error {
	return d.Check(make([]domain.Band, img.BandCount))
}

func (s *Service) displayDir(img domain.Image, d domain.Display) string {
	return filepath.Join(s.imageDir(img.ID), domain.DisplaysFolder, d.Key())
}

// prepareDisplay makes the folder of a display, or notes that it was used. The
// time of the folder is when it was used last.
func (s *Service) prepareDisplay(ctx context.Context, img domain.Image, d domain.Display) error {
	folder := s.displayDir(img, d)
	// Making, touching and removing the displays of an image take this lock. It
	// is not the lock of the image, so that the map does not wait.
	lock := s.lock("displays/" + img.ID)

	// A folder that is there is complete. So its tiles do not wait while another
	// display is made: then the time of this use is not noted.
	if info, err := os.Stat(folder); err == nil {
		if time.Since(info.ModTime()) >= usedStep {
			select {
			case lock <- struct{}{}:
				markUsed(folder)
				<-lock
			default:
			}
		}
		return nil
	}

	if err := take(ctx, lock); err != nil {
		return err
	}
	defer func() { <-lock }()
	// Another request can have made it while this one waited.
	if _, err := os.Stat(folder); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := take(ctx, s.jobs); err != nil {
		return err
	}
	defer func() { <-s.jobs }()
	dir := s.imageDir(img.ID)
	if err := s.renderer.PrepareDisplay(ctx, filepath.Join(dir, originalFile), dir, d); err != nil {
		return err
	}
	markUsed(folder)
	removeOldDisplays(filepath.Dir(folder), d.Key())
	return nil
}

// markUsed sets the time of a display folder to now. A failure only makes the
// display go earlier, so it does not fail the request.
func markUsed(folder string) {
	now := time.Now()
	if err := os.Chtimes(folder, now, now); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("service: note the use of a display: %v", err)
	}
}

// removeOldDisplays removes the displays that were used longest ago until at
// most maxDisplays are left, never the display keep. A folder that cannot be
// renamed stays until the next time: for example when a leftover has the new
// name, and the rights do not allow to remove it.
func removeOldDisplays(parent, keep string) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		log.Printf("service: list the displays: %v", err)
		return
	}
	type display struct {
		name string
		used time.Time
	}
	var others []display
	for _, e := range entries {
		switch {
		case strings.HasPrefix(e.Name(), removedPrefix):
			// What an earlier removal left.
			_ = os.RemoveAll(filepath.Join(parent, e.Name()))
		// A key has no "-"; a temporary folder has one.
		case e.Name() != keep && !strings.Contains(e.Name(), "-"):
			if info, err := e.Info(); err == nil {
				others = append(others, display{e.Name(), info.ModTime()})
			}
		}
	}
	slices.SortFunc(others, func(a, b display) int {
		return cmp.Or(a.used.Compare(b.used), strings.Compare(a.name, b.name))
	})
	// keep is one of the displays that stay.
	for i := range max(0, len(others)-(maxDisplays-1)) {
		removed := filepath.Join(parent, removedPrefix+others[i].name)
		// The rename comes first, so that no request sees a part of a display.
		if err := os.Rename(filepath.Join(parent, others[i].name), removed); err != nil {
			continue
		}
		if err := os.RemoveAll(removed); err != nil {
			log.Printf("service: remove an old display: %v", err)
		}
	}
}
