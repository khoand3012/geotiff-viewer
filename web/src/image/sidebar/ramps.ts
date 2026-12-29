// The colours of each ramp, from low to high: a copy of
// internal/domain/ramps.go, which a test compares with it. The page needs them
// only for the strip in the choice of the ramp.
export const RAMPS = {
  grey: '#000000 #ffffff',
  viridis: '#440154 #48186a #472d7b #424086 #3b528b #33638d #2c728e #26828e #21918c #1f9f88 #27ad81 #3dbc74 #5cc863 #81d34d #aadc32 #d5e21a #fde725',
  magma: '#000004 #0a0822 #1d1147 #36106b #51127c #6a1c81 #832681 #9c2e7f #b73779 #cf4070 #e55064 #f4695c #fb8761 #fea571 #fec287 #fde0a1 #fcfdbf',
  cividis: '#00224e #002e6a #1a386f #32436d #434e6c #535a6d #61656f #6f7073 #7d7c78 #8b8778 #9a9376 #aaa073 #bbad6d #ccba64 #ddc858 #efd748 #fee838',
  RdBu: '#b2182b #d6604d #f4a582 #fddbc7 #f7f7f7 #d1e5f0 #92c5de #4393c3 #2166ac',
  BrBG: '#8c510a #bf812d #dfc27d #f6e8c3 #f5f5f5 #c7eae5 #80cdc1 #35978f #01665e',
}

export type RampName = keyof typeof RAMPS

// A strip from the first colour to the last.
export const gradient = (colours: string[]) => `linear-gradient(to right, ${colours.join(', ')})`
