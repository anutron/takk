import { expect, test } from 'claude-code/testing'

const BAND = { plugin: 'takk', component: 'AbovePrompt', props: { hasSurvey: false, isCollapsed: false, isWorking: false, maxRows: 4, bodyColumns: 60, scroll: { offset: 0, bodyRows: 4 }, view: {} }, surface: 'terminal' } as const

test('the band shows open and answered counts', async ($, on) => {
  on('state.get', (_, e) => ({
    value: { value: e.key === 'status' ? { open: 4, answered: 2, isOffline: false } : null, version: 1 },
  }))
  const ui = await $.ui.mount(BAND)
  expect((await ui.find({ type: 'Text', text: /4 open/ }))?.text).toContain('board: 4 open')
  expect((await ui.find({ type: 'Text', text: /2 answered/ }))?.text).toContain('2 answered')
  await ui.unmount()
})

test('the band flags an unreachable board', async ($, on) => {
  on('state.get', () => ({ value: { value: { open: 1, answered: 0, isOffline: true }, version: 1 } }))
  const ui = await $.ui.mount(BAND)
  expect(await ui.find({ type: 'Text', text: /offline/ })).toBeTruthy()
  await ui.unmount()
})

test('the band stays out of the way with no status', async ($, on) => {
  on('state.get', () => ({ value: { value: null, version: 1 } }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>engine</Text>
  })
  const ui = await $.ui.mount(BAND)
  expect(await ui.find({ type: 'Text', text: /board:/ })).toBeFalsy()
  await ui.unmount()
})

test('a survey suppresses the band even with pending answers', async ($, on) => {
  on('state.get', () => ({ value: { value: { open: 1, answered: 2, isOffline: false }, version: 1 } }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>survey</Text>
  })
  const ui = await $.ui.mount({ ...BAND, props: { ...BAND.props, hasSurvey: true } })
  expect(await ui.find({ type: 'Text', text: /survey/ })).toBeTruthy()
  expect(await ui.find({ type: 'Text', text: /board:/ })).toBeFalsy()
  await ui.unmount()
})
