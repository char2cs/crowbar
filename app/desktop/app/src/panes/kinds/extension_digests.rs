use std::sync::Arc;

use panehost::{
    ExtensionView, ExtensionViews, Found, IdeTab, IdeTabs, Installs, Offer, PaneMenus, PaneTables,
    UiDigests, ViewScope,
};
use protocol::{ExtensionId, HostId};
use store::extensions::{EntryView, HostExtensionSet};
use tokio::runtime::Handle;

pub(crate) struct ExtensionDigests {
    set: Arc<HostExtensionSet>,
    runtime: Handle,
}

impl ExtensionDigests {
    pub(crate) fn new(
        set: Arc<HostExtensionSet>,
        runtime: Handle,
        tables: &PaneTables,
    ) -> Self {
        let (menus, installs, ide_tabs, views) = (
            tables.menus.clone(),
            tables.installs.clone(),
            tables.ide_tabs.clone(),
            tables.views.clone(),
        );
        set.on_contributions(move |host, entries| {
            declare_menus(&menus, host, entries);
            declare_installs(&installs, host, entries);
            declare_ide_tabs(&ide_tabs, host, entries);
            declare_views(&views, host, entries);
        });
        Self { set, runtime }
    }
}

impl UiDigests for ExtensionDigests {
    fn digest(
        &self,
        (host, extension): (HostId, ExtensionId),
        found: Found,
    ) {
        let set = Arc::clone(&self.set);
        self.runtime.spawn(async move {
            let digest = set.ui_digest(&host, extension.as_str()).await;
            found(digest.map_err(|error| protocol::Error::HostUnavailable(Box::new(error))));
        });
    }
}

fn declare_menus(
    menus: &PaneMenus,
    host: &HostId,
    entries: &[EntryView],
) {
    let items = entries.iter().filter_map(|entry| {
        let extension = ExtensionId::new(&entry.id).ok()?;
        Some((extension, entry.menu_item_ids()))
    });
    menus.declared().declare(host, items);
}

fn declare_installs(
    installs: &Installs,
    host: &HostId,
    entries: &[EntryView],
) {
    let items = entries.iter().filter_map(|entry| {
        let extension = ExtensionId::new(&entry.id).ok()?;
        Some((extension, entry.install_id.clone()))
    });
    installs.declare(host, items);
}

fn declare_ide_tabs(
    ide_tabs: &IdeTabs,
    host: &HostId,
    entries: &[EntryView],
) {
    let tabs = entries
        .iter()
        .flat_map(tabs_of)
        .filter(|tab| tab.type_id().is_ok());
    ide_tabs.declare(host, tabs);
}

fn declare_views(
    views: &ExtensionViews,
    host: &HostId,
    entries: &[EntryView],
) {
    let declared = entries
        .iter()
        .flat_map(views_of)
        .filter(|view| view.type_id().is_ok());
    views.declare(host, declared);
}

fn views_of(entry: &EntryView) -> Vec<ExtensionView> {
    let Ok(extension) = ExtensionId::new(&entry.id) else {
        return Vec::new();
    };
    let declared = |view: &store::extensions::ViewDecl| declared_view(&extension, view);
    entry.views.iter().filter_map(declared).collect()
}

fn declared_view(
    extension: &ExtensionId,
    view: &store::extensions::ViewDecl,
) -> Option<ExtensionView> {
    Some(ExtensionView {
        extension: extension.clone(),
        id: view.id.clone(),
        entry: view.entry.clone(),
        scope: ViewScope::parse(&view.applies_to)?,
    })
}

fn tabs_of(entry: &EntryView) -> Vec<IdeTab> {
    let Ok(extension) = ExtensionId::new(&entry.id) else {
        return Vec::new();
    };
    entry
        .ide_tabs
        .iter()
        .map(|tab| IdeTab {
            extension: extension.clone(),
            id: tab.id.clone(),
            title: tab.title.clone(),
            entry: tab.entry.clone(),
            offer: Offer::parse(&tab.when),
            opened_by: opened_by(entry, &tab.id),
        })
        .collect()
}

fn opened_by(
    entry: &EntryView,
    tab: &str,
) -> Vec<String> {
    entry
        .commands
        .iter()
        .filter(|command| {
            command
                .opens
                .as_ref()
                .is_some_and(|opens| opens.ide_tab == tab)
        })
        .map(|command| command.id.clone())
        .collect()
}

#[cfg(test)]
mod tests {
    use std::collections::VecDeque;
    use std::sync::Mutex;

    use daemonapi::{Connection, Dial, Error, Opening};
    use protocol::{
        DaemonRequest, DaemonResponse, DaemonTransport, RelayEndpoint, RelayScope, Responder,
    };
    use store::extensions::Dials;
    use tokio::sync::{mpsc, oneshot};

    use super::*;

    type Owner = (HostId, ExtensionId);
    type Tables = PaneTables;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","uiDigest":"sha256:ab","installId":"i-9","actions":["#,
        r#"{"id":"git.lock","placement":"menu"},{"id":"git.hover","placement":"hover"}],"#,
        r#""ideTabs":[{"id":"review","title":"Review","entry":"ui/index.html#review","when":"thread"}],"#,
        r#""views":[{"id":"board","entry":"ui/index.html#board","for":"folder"},{"id":"odd","for":"nowhere"}],"#,
        r#""commands":[{"id":"git.openReview","opens":{"ideTab":"review"}},{"id":"git.other"}]}]}"#,
    );
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;

    struct Daemon {
        asked: Mutex<Vec<String>>,
        answers: bool,
    }

    impl Daemon {
        fn up() -> Arc<Self> {
            Arc::new(Self {
                asked: Mutex::new(Vec::new()),
                answers: true,
            })
        }

        fn down() -> Arc<Self> {
            Arc::new(Self {
                asked: Mutex::new(Vec::new()),
                answers: false,
            })
        }

        fn answer(
            &self,
            path: &str,
        ) -> protocol::Result<DaemonResponse> {
            let data = Self::body(path);
            let body = format!(r#"{{"success":true,"data":{data}}}"#).into_bytes();
            self.answers
                .then(|| DaemonResponse::new(200, Vec::new(), body))
                .ok_or(protocol::Error::Timeout)
        }

        fn body(path: &str) -> &'static str {
            match path {
                "/v1/extensions/contributions" => CONTRIBUTIONS,
                "/v1/extensions" => RECORDS,
                _ => "[]",
            }
        }
    }

    impl DaemonTransport for Daemon {
        fn request(
            &self,
            request: DaemonRequest,
            respond: Responder,
        ) {
            self.asked.lock().unwrap().push(request.host().to_string());
            respond(self.answer(request.target().as_str()));
        }

        fn relay_endpoint(
            &self,
            scope: &RelayScope,
        ) -> protocol::Result<RelayEndpoint> {
            self.asked.lock().unwrap().push(scope.host().to_string());
            Err(protocol::Error::Timeout)
        }
    }

    struct Streams {
        queue: Mutex<VecDeque<Connection>>,
        _peer: (mpsc::Sender<String>, Mutex<mpsc::UnboundedReceiver<String>>),
    }

    impl Streams {
        fn open_to_one_connection() -> Arc<Self> {
            let (frames, incoming) = mpsc::channel(8);
            let (outgoing, requests) = mpsc::unbounded_channel();
            Arc::new(Self {
                queue: Mutex::new(VecDeque::from([Connection { incoming, outgoing }])),
                _peer: (frames, Mutex::new(requests)),
            })
        }

        fn closed() -> Arc<Self> {
            let (frames, _) = mpsc::channel(1);
            let (_, requests) = mpsc::unbounded_channel();
            Arc::new(Self {
                queue: Mutex::default(),
                _peer: (frames, Mutex::new(requests)),
            })
        }
    }

    impl Dial for Streams {
        fn open(&self) -> Opening<'_> {
            let next = self.queue.lock().unwrap().pop_front();
            let opened = next.ok_or_else(|| Error::Stream("no stream".into()));
            Box::pin(std::future::ready(opened))
        }
    }

    fn dials(streams: Arc<Streams>) -> Dials {
        Arc::new(move |_| Arc::clone(&streams) as Arc<dyn Dial>)
    }

    fn owner(
        host: &str,
        extension: &str,
    ) -> Owner {
        (
            HostId::new(host).unwrap(),
            ExtensionId::new(extension).unwrap(),
        )
    }

    async fn looked_up(
        daemon: &Arc<Daemon>,
        streams: Arc<Streams>,
    ) -> (Tables, protocol::Result<Option<String>>) {
        let transport = Arc::clone(daemon) as Arc<dyn DaemonTransport>;
        let set = HostExtensionSet::with_dials(transport, dials(streams));
        let tables = PaneTables::default();
        let digests = ExtensionDigests::new(Arc::new(set), Handle::current(), &tables);
        let (sender, receiver) = oneshot::channel();
        digests.digest(
            owner("build-box", "git"),
            Box::new(move |digest| assert!(sender.send(digest).is_ok())),
        );
        (tables, receiver.await.unwrap())
    }

    fn declared(
        menus: &PaneMenus,
        cases: &[(Owner, &str)],
    ) -> Vec<bool> {
        let declares = |(who, id): &(Owner, &str)| menus.declared().declares(who, id);
        cases.iter().map(declares).collect()
    }

    #[tokio::test]
    async fn a_reachable_host_declares_exactly_its_menu_items_when_its_digest_is_looked_up() {
        let streams = Streams::open_to_one_connection();
        let (tables, digest) = looked_up(&Daemon::up(), streams).await;
        let PaneTables {
            menus,
            installs,
            ide_tabs,
            views,
            ..
        } = tables;
        assert_eq!(digest.unwrap().as_deref(), Some("sha256:ab"));
        let cases = [
            (owner("build-box", "git"), "git.lock"),
            (owner("build-box", "git"), "git.hover"),
            (owner("build-box", "draw"), "git.lock"),
            (owner("local", "git"), "git.lock"),
        ];
        assert_eq!(declared(&menus, &cases), vec![true, false, false, false]);
        assert_eq!(installs.of(&owner("build-box", "git")), "i-9");
        assert_eq!(installs.of(&owner("local", "git")), "");
        let host = HostId::new("build-box").unwrap();
        let review = ide_tabs.opened_by(&host, "git.openReview").unwrap();
        assert_eq!(review.id, "review");
        assert_eq!(review.offer, Offer::Thread);
        assert_eq!(review.opened_by, ["git.openReview"]);
        assert!(ide_tabs.opened_by(&host, "git.other").is_none());
        assert!(!ide_tabs.declared(&HostId::new("local").unwrap()));
        let declared: Vec<(String, ViewScope)> = views
            .of(&host)
            .into_iter()
            .map(|view| (view.id, view.scope))
            .collect();
        assert_eq!(declared, [("board".to_owned(), ViewScope::Folder)]);
        assert_eq!(views.of(&HostId::new("local").unwrap()), []);
    }

    #[tokio::test]
    async fn an_unreachable_host_has_no_bundle_declares_nothing_and_is_asked_only_about_itself() {
        let daemon = Daemon::down();
        let (tables, digest) = looked_up(&daemon, Streams::closed()).await;
        let PaneTables {
            menus,
            installs,
            ide_tabs,
            ..
        } = tables;
        assert!(matches!(digest, Err(protocol::Error::HostUnavailable(_))));
        let cases = [(owner("build-box", "git"), "git.lock")];
        assert_eq!(declared(&menus, &cases), vec![false]);
        assert_eq!(installs.of(&owner("build-box", "git")), "");
        assert!(!ide_tabs.declared(&HostId::new("build-box").unwrap()));
        let asked = daemon.asked.lock().unwrap();
        assert!(asked.iter().all(|asked| asked == "build-box"), "{asked:?}");
    }
}
