// 9-slice frames for panels and buttons, used as CSS border images.
import { Canvas } from './canvas.mjs'

const INK = '#3b2a3a'

function frame(fill, light, dark) {
  const c = new Canvas(12, 12)
  c.rect(2, 0, 8, 12, INK).rect(0, 2, 12, 8, INK).rect(1, 1, 10, 10, INK)
  c.rect(2, 1, 8, 10, fill).rect(1, 2, 10, 8, fill)
  c.rect(2, 1, 8, 1, light).rect(1, 2, 1, 7, light)
  c.rect(2, 9, 8, 2, dark).rect(10, 2, 1, 8, dark)
  return c
}

export const ui = {
  'ui.panel': frame('#fff4dc', '#fffdf5', '#e3cfa8'),
  'ui.button': frame('#f2b84b', '#ffdb8a', '#c98a2b'),
  'ui.button.primary': frame('#5a9e5a', '#8cc97f', '#3d7345'),
  'ui.button.danger': frame('#d9583b', '#f08a6a', '#a83e2a'),
  'ui.button.quiet': frame('#e9d8b8', '#f7ebd2', '#cbb489'),
  'ui.input': (() => {
    const c = frame('#fffdf5', '#e3cfa8', '#fffdf5')
    return c
  })(),
}
