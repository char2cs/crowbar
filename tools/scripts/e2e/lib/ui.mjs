const activeSlot = () =>
  document.querySelector('[data-workspace-slot][data-active="true"]')?.dataset.workspaceSlot ?? null

const pressNewChat = () => {
  const mac = /Mac/i.test(navigator.platform)
  document.body.dispatchEvent(
    new KeyboardEvent('keydown', {
      key: 'n',
      code: 'KeyN',
      metaKey: mac,
      ctrlKey: !mac,
      bubbles: true,
      cancelable: true,
    }),
  )
  return true
}

export function untilActive(driver, id) {
  return driver.until(
    `workspace ${id} to be the active one`,
    (want) =>
      document.querySelector('[data-workspace-slot][data-active="true"]')?.dataset.workspaceSlot ===
      want,
    id,
  )
}

const route = (id) => {
  if (location.hash !== `#/ide/${id}`) location.hash = `#/ide/${id}`
  return true
}

export function showSpace(driver, spaceId) {
  return driver.eval(route, spaceId)
}

export async function newThread(driver, spaceId) {
  await driver.until(
    `space ${spaceId} to be shown`,
    (id) => {
      if (location.hash !== `#/ide/${id}`) location.hash = `#/ide/${id}`
      return (
        document.querySelector('[data-workspace-slot][data-active="true"]')?.dataset
          .workspaceSlot === id
      )
    },
    spaceId,
  )
  await driver.eval(pressNewChat)
  const id = await driver.until(
    `a new thread to be shown in space ${spaceId}`,
    (space) => {
      const slot = document.querySelector('[data-workspace-slot][data-active="true"]')
      return slot && slot.dataset.workspaceSlot !== space ? slot.dataset.workspaceSlot : null
    },
    spaceId,
  )
  return { id, spaceId }
}

export const shownThread = (driver) => driver.eval(activeSlot)

export function untilShown(driver, description, needle) {
  return driver.until(
    description,
    (text) => {
      const closed = ['agent-work-group', 'agent-activity-strip']
        .map((id) => `[data-testid="${id}"] > button[aria-expanded="false"]`)
        .join(', ')
      const view = document.querySelector('[data-view-root]:not([data-parked-view])')
      for (const toggle of view?.querySelectorAll(closed) ?? []) toggle.click()
      return !!view?.textContent.includes(text)
    },
    needle,
  )
}
