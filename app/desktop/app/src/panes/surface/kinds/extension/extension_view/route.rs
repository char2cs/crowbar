use panehost::ExtensionView;
use protocol::{PaneTypeId, Params};
use store::extensions::ViewTarget;

use crate::error::Result;
use crate::panes::surface::kinds::core::core_panes::{chat_type, folder_type};
use crate::panes::surface::kinds::extension::extension_view::params;

#[derive(Debug, PartialEq, Eq)]
pub(crate) enum Route {
    Keep,
    View(PaneTypeId, Params),
    Refuse,
}

pub(crate) fn of_thread(
    target: Option<ViewTarget>,
    thread: &str,
    declared: impl Fn(&ViewTarget) -> Option<ExtensionView>,
) -> Result<Route> {
    let Some(target) = target else {
        return Ok(Route::Keep);
    };
    if !target.on {
        return Ok(Route::Refuse);
    }
    let Some(view) = declared(&target) else {
        return Ok(Route::Keep);
    };
    let params = params::thread_view(thread, &view)?;
    Ok(Route::View(chat_type()?, params))
}

pub(crate) fn of_folder(
    target: Option<ViewTarget>,
    folder: &str,
    declared: impl Fn(&ViewTarget) -> Option<ExtensionView>,
) -> Result<Route> {
    let Some(target) = target else {
        return Ok(Route::Refuse);
    };
    let Some(view) = declared(&target).filter(|_| target.on) else {
        return Ok(Route::Refuse);
    };
    let params = params::folder_view(folder, &view)?;
    Ok(Route::View(folder_type()?, params))
}

#[cfg(test)]
mod tests {
    use panehost::ViewScope;
    use protocol::ExtensionId;

    use super::*;

    fn on() -> ViewTarget {
        ViewTarget {
            extension: "dw".into(),
            name: "Deterministic Workflows".into(),
            view: "board".into(),
            on: true,
        }
    }

    fn off() -> ViewTarget {
        ViewTarget { on: false, ..on() }
    }

    fn declared(target: &ViewTarget) -> Option<ExtensionView> {
        let extension = ExtensionId::new(&target.extension).ok()?;
        Some(ExtensionView {
            extension,
            id: target.view.clone(),
            entry: "ui/index.html#board".into(),
            scope: ViewScope::Folder,
        })
    }

    fn undeclared(_: &ViewTarget) -> Option<ExtensionView> {
        None
    }

    type Seen = (String, Option<String>, Option<String>);

    fn opened(route: Route) -> Option<Seen> {
        let Route::View(type_id, params) = route else {
            return None;
        };
        let folder = params.get("folderId").map(str::to_owned);
        let thread = params.get("threadId").map(str::to_owned);
        Some((type_id.to_string(), folder, thread))
    }

    #[test]
    fn a_thread_opens_its_owners_view_unless_it_has_none_and_is_refused_while_the_owner_is_off() {
        let view = Some(("core.chat".to_owned(), None, Some("t1".to_owned())));
        assert_eq!(opened(of_thread(Some(on()), "t1", declared).unwrap()), view);
        let keep = of_thread(None, "t1", declared).unwrap();
        assert_eq!(keep, Route::Keep, "a thread of no owner is a chat");
        let unknown = of_thread(Some(on()), "t1", undeclared).unwrap();
        assert_eq!(
            unknown,
            Route::Keep,
            "a view not offered yet leaves the chat"
        );
        let refused = of_thread(Some(off()), "t1", declared).unwrap();
        assert_eq!(refused, Route::Refuse, "owner off");
    }

    #[test]
    fn a_folder_opens_its_view_only_while_its_owner_is_on_and_offers_it() {
        let view = Some(("core.folder".to_owned(), Some("f1".to_owned()), None));
        assert_eq!(opened(of_folder(Some(on()), "f1", declared).unwrap()), view);
        let refused = [
            of_folder(None, "f1", declared).unwrap(),
            of_folder(Some(off()), "f1", declared).unwrap(),
            of_folder(Some(on()), "f1", undeclared).unwrap(),
        ];
        assert!(refused.iter().all(|route| *route == Route::Refuse));
    }
}
