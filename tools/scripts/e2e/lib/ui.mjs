export async function openChat(driver, chatId) {
  await driver.until(
    `Recents row of chat ${chatId}`,
    (id) => {
      if (document.querySelector(`[data-testid="recents-row-${id}"]`)) return true
      document.querySelector(`[data-sidebar-row-id="${id}"]`)?.click()
      return false
    },
    chatId,
    { timeout: 30_000 },
  )
}

export function untilShown(driver, description, needle) {
  return driver.until(
    description,
    (text) => {
      const closed = ['agent-work-group', 'agent-activity-strip']
        .map((id) => `[data-testid="${id}"] > button[aria-expanded="false"]`)
        .join(', ')
      for (const toggle of document.querySelectorAll(closed)) toggle.click()
      return document.body.textContent.includes(text)
    },
    needle,
  )
}

export function focusRecent(driver, chatId) {
  return driver.eval((id) => {
    const row = document.querySelector(`[data-testid="recents-row-${id}"] [role="treeitem"]`)
    if (!row) return false
    row.click()
    return true
  }, chatId)
}

export async function closeAllViews(driver) {
  const count = () => document.querySelectorAll('[data-testid^="recents-row-"]').length
  for (;;) {
    const before = await driver.eval(count)
    if (!before) return
    await driver.eval(() => {
      document.querySelector('[data-testid^="recents-row-"] button[aria-label^="Close "]').click()
      return true
    })
    await driver.until(
      'a Recents row to disappear',
      (n) => document.querySelectorAll('[data-testid^="recents-row-"]').length < n,
      before,
    )
  }
}

export async function reload(driver) {
  await driver.eval(() => {
    window.__e2eReloading = true
    setTimeout(() => location.reload(), 0)
    return true
  })
  await driver.until(
    'the page to reload',
    () => !window.__e2eReloading && !!document.querySelector('[data-slot="console-dock"]'),
    null,
    { timeout: 60_000 },
  )
}
