import { act, cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import UploadForm from './UploadForm.tsx'

afterEach(cleanup)

// startUpload gives null for a refused file and for a failed request.
async function submit(file: File) {
  const startUpload = vi.fn(async () => null)
  // applyAccept is off so that the test can choose a wrong file.
  const user = userEvent.setup({ applyAccept: false })
  render(
    <UploadForm
      maxFileBytes={null}
      upload={null}
      uploadMessage={null}
      startUpload={startUpload}
      setUploadMessage={() => {}}
    />,
  )
  const input = screen.getByLabelText<HTMLInputElement>(/geotiff file/i)
  await user.upload(input, file)
  await user.click(screen.getByRole('button', { name: 'Upload' }))
  await act(async () => {}) // the rest of the submit, after startUpload
  expect(startUpload).toHaveBeenCalledExactlyOnceWith(file)
  return input
}

describe('the file input', () => {
  it('keeps a refused file', async () => {
    const input = await submit(new File(['data'], 'photo.png'))
    expect(input.files).toHaveLength(1)
  })

  it('is emptied after a failed request', async () => {
    const input = await submit(new File(['data'], 'a.tif'))
    expect(input.files).toHaveLength(0)
  })
})
