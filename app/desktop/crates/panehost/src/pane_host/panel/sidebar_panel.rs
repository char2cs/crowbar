use std::collections::BTreeMap;

use layout::{Layout, PaneInstance};
use protocol::{PaneId, PaneState, PaneTypeId, Params};
use webview::ParentWindow;

use crate::catalog::{Multiplicity, PaneKind, PaneLifecycle, PaneType, Surface};
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::reconcile::LayoutSnapshot;

pub(crate) const THREAD_ID: &str = "threadId";
pub(crate) const FOLDER_ID: &str = "folderId";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SidebarPanel {
    pub extension: String,
    pub panel: String,
    pub entry: String,
    pub thread_id: Option<String>,
    pub folder_id: Option<String>,
    pub window: Option<u64>,
}

impl SidebarPanel {
    pub(crate) fn pane_id(&self) -> Result<PaneId> {
        let page = format!("sidebar:{}.{}", self.extension, self.panel);
        let owned = self
            .window
            .map(|window| format!("{page}:{window}"))
            .unwrap_or(page);
        Ok(PaneId::new(owned)?)
    }

    fn pane_type(&self) -> Result<PaneType> {
        Ok(PaneType {
            id: PaneTypeId::new(format!("ext.{}.{}", self.extension, self.panel))?,
            title: self.panel.clone(),
            entry: self.entry.clone(),
            kind: PaneKind::Web,
            lifecycle: PaneLifecycle::Parkable,
            multiplicity: Multiplicity::Single,
            surface: Some(Surface::SidebarColumn),
        })
    }

    fn params(&self) -> Result<Params> {
        let context = [(THREAD_ID, &self.thread_id), (FOLDER_ID, &self.folder_id)];
        let mut params = Params::default();
        for (key, value) in context.into_iter().filter_map(held) {
            params = params.with(key, value)?;
        }
        Ok(params)
    }

    fn instance(&self) -> Result<PaneInstance> {
        Ok(PaneInstance {
            pane_id: self.pane_id()?,
            type_id: self.pane_type()?.id,
            params: self.params()?,
            state: PaneState::default(),
        })
    }
}

fn held<'a>((key, value): (&'static str, &'a Option<String>)) -> Option<(&'static str, &'a str)> {
    value.as_deref().map(|value| (key, value))
}

pub(crate) fn instance_of<'a>(
    panels: &'a BTreeMap<PaneId, PaneInstance>,
    layout: &'a Layout,
    pane: &PaneId,
) -> Option<&'a PaneInstance> {
    panels.get(pane).or_else(|| layout.pane(pane))
}

impl PaneHost {
    #[must_use]
    pub fn is_panel(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.panels.contains_key(pane)
    }

    pub fn panel_ids(&self) -> impl Iterator<Item = &PaneId> {
        self.panels.keys()
    }

    pub(crate) fn host_panels(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Result<()> {
        let open: Vec<ParentWindow> = snapshot.windows().map(|window| window.parent).collect();
        let (panes, pool) = (&self.panes, &self.pool);
        self.panels.retain(|id, _| {
            let held = panes.get(id).and_then(|runtime| runtime.slot);
            let slot = held.and_then(|slot| pool.get(slot));
            slot.is_some_and(|slot| open.contains(&slot.parent))
        });
        snapshot
            .shown()
            .filter_map(|shown| shown.panel.as_ref())
            .try_for_each(|panel| self.host_panel(panel))
    }

    fn host_panel(
        &mut self,
        panel: &SidebarPanel,
    ) -> Result<()> {
        let pane_type = panel.pane_type()?;
        if self.registry.get(&pane_type.id) != Some(&pane_type) {
            self.registry.unregister(&pane_type.id);
            self.registry.register(pane_type)?;
        }
        let instance = panel.instance()?;
        self.panels.insert(instance.pane_id.clone(), instance);
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use protocol::Lifecycle;
    use webview::Call;

    use super::*;
    use crate::pane_host::reconcile::{Keyboard, PaneDisplay, PaneWindow, VisiblePane};
    use crate::test_support::{
        Fixture, WINDOW, bounds, fixture, last_lifecycle, lifecycle_events, register,
    };

    const PANE: &str = "sidebar:git.changes";
    const TYPE: &str = "ext.git.changes";

    fn named(panel: &str) -> SidebarPanel {
        SidebarPanel {
            panel: panel.into(),
            ..changes(None, None)
        }
    }

    fn changes(
        thread: Option<&str>,
        folder: Option<&str>,
    ) -> SidebarPanel {
        SidebarPanel {
            extension: "git".into(),
            panel: "changes".into(),
            entry: "ui/changes.html".into(),
            thread_id: thread.map(Into::into),
            folder_id: folder.map(Into::into),
            window: None,
        }
    }

    fn context_of(mock: &webview::MockPlatform) -> (Option<String>, Option<String>) {
        let (_, params) = last_lifecycle(mock).unwrap();
        let held = |key| params.get(key).map(str::to_owned);
        (held("threadId"), held("folderId"))
    }

    type Context = (Option<String>, Option<String>);

    struct Case {
        name: &'static str,
        syncs: Vec<Option<SidebarPanel>>,
        context: Option<Context>,
        views: usize,
        lifecycles: usize,
    }

    fn held(
        thread: &str,
        folder: Option<&str>,
    ) -> Context {
        (Some(thread.into()), folder.map(Into::into))
    }

    fn rotating() -> Case {
        Case {
            name: "a third hidden panel destroys the least recently shown",
            syncs: ["a", "b", "c", "d"]
                .map(|panel| Some(named(panel)))
                .to_vec(),
            context: None,
            views: 3,
            lifecycles: 5,
        }
    }

    fn cases() -> Vec<Case> {
        vec![
            rotating(),
            Case {
                name: "mounts with the context",
                syncs: vec![Some(changes(Some("t1"), Some("f1")))],
                context: Some(held("t1", Some("f1"))),
                views: 1,
                lifecycles: 1,
            },
            Case {
                name: "a new context reaches the page",
                syncs: vec![
                    Some(changes(Some("t1"), None)),
                    Some(changes(Some("t2"), Some("f2"))),
                ],
                context: Some(held("t2", Some("f2"))),
                views: 1,
                lifecycles: 2,
            },
            Case {
                name: "an unchanged context sends nothing",
                syncs: vec![
                    Some(changes(Some("t1"), None)),
                    Some(changes(Some("t1"), None)),
                ],
                context: Some(held("t1", None)),
                views: 1,
                lifecycles: 1,
            },
            Case {
                name: "an unlisted panel stays loaded, hidden",
                syncs: vec![Some(changes(None, None)), None],
                context: None,
                views: 1,
                lifecycles: 1,
            },
        ]
    }

    fn sync_hosted(
        f: &mut Fixture,
        seen: &mut Vec<String>,
        panel: Option<SidebarPanel>,
    ) {
        let name = panel.as_ref().map(|panel| panel.panel.clone());
        f.sync_panel(panel);
        let Some(name) = name.filter(|name| !seen.contains(name)) else {
            return;
        };
        register(
            f,
            &format!("sidebar:git.{name}"),
            &format!("ext.git.{name}"),
        );
        seen.push(name);
    }

    fn play(syncs: Vec<Option<SidebarPanel>>) -> Fixture {
        let mut f = fixture();
        let mut seen = Vec::new();
        for panel in syncs {
            sync_hosted(&mut f, &mut seen, panel);
        }
        f
    }

    #[test]
    fn a_sidebar_panel_is_hosted_by_the_pane_host_while_it_is_visible() {
        for case in cases() {
            let f = play(case.syncs);
            assert_eq!(f.host.web_view_count(), case.views, "{}", case.name);
            assert_eq!(
                lifecycle_events(&f.mock).len(),
                case.lifecycles,
                "{}",
                case.name
            );
            let seen = case.context.as_ref().map(|_| context_of(&f.mock));
            assert_eq!(seen, case.context, "{}", case.name);
        }
    }

    #[test]
    fn a_panel_opens_at_its_extension_route_in_the_web_display() {
        let mut f = fixture();
        f.sync_panel(Some(changes(None, None)));
        let navigated = f.mock.calls().into_iter().find_map(|call| match call {
            Call::Navigate { url, .. } => Some(url),
            _ => None,
        });
        assert_eq!(
            navigated.as_deref(),
            Some("crowbar://local/panes/ext/git/changes.html?t=ext.git.changes&g=1")
        );
        register(&mut f, PANE, TYPE);
        assert_eq!(last_lifecycle(&f.mock).unwrap().0, Lifecycle::Mount);
        assert_eq!(
            f.host.display(&PaneId::new(PANE).unwrap()),
            PaneDisplay::Web
        );
    }

    const POPPED: ParentWindow = ParentWindow::X11(2);

    fn column(
        parent: ParentWindow,
        panel: Option<SidebarPanel>,
    ) -> PaneWindow {
        let shown = panel.map(|panel| {
            VisiblePane::sidebar(panel, bounds(), webview::Corners::default()).unwrap()
        });
        PaneWindow::new(parent, shown.into_iter().collect())
    }

    fn popped(panel: &str) -> SidebarPanel {
        SidebarPanel {
            window: Some(7),
            ..named(panel)
        }
    }

    fn show_both(
        f: &mut Fixture,
        (main, pip): (&str, &str),
    ) {
        let windows = vec![
            column(WINDOW, Some(named(main))),
            column(POPPED, Some(popped(pip))),
        ];
        f.sync_windows(&[], windows, (None, Keyboard::Pane));
        for (panel, suffix) in [(main, ""), (pip, ":7")] {
            register(
                f,
                &format!("sidebar:git.{panel}{suffix}"),
                &format!("ext.git.{panel}"),
            );
        }
    }

    const SHOWN: [(&str, &str); 3] = [("a", "a"), ("b", "b"), ("c", "b")];

    #[test]
    fn each_window_keeps_its_own_hidden_pages_and_loses_them_all_when_it_closes() {
        let mut f = fixture();
        for panels in SHOWN {
            show_both(&mut f, panels);
        }
        assert_eq!(f.host.web_view_count(), 5, "three in main, two popped out");
        let main = column(WINDOW, Some(named("c")));
        f.sync_windows(&[], vec![main], (None, Keyboard::Pane));
        assert_eq!(f.host.web_view_count(), 3, "the closed window's are gone");
    }
}
