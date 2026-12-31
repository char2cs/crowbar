import { expect, test } from 'bun:test'
import { storyOf, tableOf } from './report.mjs'

const SCREEN = {
  area: { x: 0, y: 0, width: 402, height: 874 },
  parts: [
    {
      id: 'space s1',
      label: 'Studio',
      role: 'button',
      value: '4 threads',
      states: ['selected'],
      area: { x: 62.4, y: 70, width: 120, height: 44 },
    },
    {
      id: '',
      label: 'Hello',
      role: 'text',
      value: null,
      states: [],
      area: { x: 1, y: 2, width: 3, height: 4 },
    },
  ],
}

test('the screen is told as a list with places', () => {
  expect(tableOf(SCREEN)).toBe(
    [
      '0,0 402×874         the screen',
      '62,70 120×44        button “Studio” [space s1] 4 threads selected',
      '1,2 3×4             text “Hello”',
    ].join('\n'),
  )
})

test('a failure says the step, what came before and what was there', () => {
  const story = storyOf({
    error: new Error('wait until label “Back” is there: did not appear'),
    steps: ['launch the app', 'tap on label “July”', 'wait until label “Back” is there'],
    screen: 'button “Studio”',
    folder: '/kept',
  })
  expect(story.split('\n')).toEqual([
    'failed: wait until label “Back” is there: did not appear',
    'steps before it:',
    '  launch the app',
    '  tap on label “July”',
    'on the screen:',
    '  button “Studio”',
    'picture, logs and the app’s state: /kept',
  ])
})
