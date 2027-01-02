const PAGE = '/src/__tests__/__fixtures__/chat/dock-page.tsx'

const load = (page) => {
  import(page).then((loaded) => {
    window.dockPage = loaded
  })
  return true
}

export async function openDockPage(d) {
  await d.eval(load, PAGE)
  await d.until('the page of the dock', () => !!window.dockPage)
}
