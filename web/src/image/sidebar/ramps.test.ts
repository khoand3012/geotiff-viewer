import { describe, expect, it } from 'vitest'
// The table of the server, as text: the two copies must not drift apart.
import server from '../../../../internal/domain/ramps.go?raw'
import { RAMPS } from './ramps.ts'

describe('RAMPS', () => {
  it('has the ramps and colours of the server', () => {
    const entries = [...server.matchAll(/"(\w+)":\s+"([#0-9a-f ]+)",/g)]

    expect(entries).toHaveLength(6)
    expect(RAMPS).toEqual(Object.fromEntries(entries.map(([, name, colours]) => [name, colours])))
  })
})
