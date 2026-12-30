use std::sync::Arc;

use gpui::{App, Entity, Subscription};
use protocol::PaneId;

use crate::panes::documents::document_request::DocumentRequest;
use crate::panes::documents::document_requests::DocumentRequests;
use crate::{EditorEvent, EditorView};

pub(crate) fn listen(
    view: &Entity<EditorView>,
    (pane, requests): (&PaneId, &DocumentRequests),
    cx: &mut App,
) -> Subscription {
    let tell = teller(pane, requests);
    cx.subscribe(view, move |_, event: &EditorEvent, _| tell(event.clone()))
}

fn teller(
    pane: &PaneId,
    requests: &DocumentRequests,
) -> impl Fn(EditorEvent) + 'static {
    let (requests, pane) = (Arc::clone(requests), pane.clone());
    move |event| requests(told(&pane, event))
}

fn told(
    pane: &PaneId,
    event: EditorEvent,
) -> DocumentRequest {
    let pane = pane.clone();
    match event {
        EditorEvent::DirtyChanged(dirty) => DocumentRequest::Dirty { pane, dirty },
        EditorEvent::SaveRequested => DocumentRequest::Save { pane },
        EditorEvent::EditsPaused => DocumentRequest::Paused { pane },
        EditorEvent::PreviewRequested => DocumentRequest::Preview { pane },
        EditorEvent::RichViewRequested => DocumentRequest::ShowRich { pane },
        EditorEvent::Definition {
            path,
            line,
            character,
        } => DocumentRequest::Definition {
            pane,
            path,
            at: (line, character),
        },
        EditorEvent::DefinitionOutside(path) => DocumentRequest::DefinitionOutside { pane, path },
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_view_s_events_reach_the_shell_as_requests_about_its_pane() {
        let pane = PaneId::new("f1").unwrap();
        let cases = [
            (
                EditorEvent::DirtyChanged(true),
                DocumentRequest::Dirty {
                    pane: pane.clone(),
                    dirty: true,
                },
            ),
            (
                EditorEvent::EditsPaused,
                DocumentRequest::Paused { pane: pane.clone() },
            ),
            (
                EditorEvent::Definition {
                    path: "src/a.ts".to_owned(),
                    line: 2,
                    character: 4,
                },
                DocumentRequest::Definition {
                    pane: pane.clone(),
                    path: "src/a.ts".to_owned(),
                    at: (2, 4),
                },
            ),
        ];
        for (event, expected) in cases {
            assert_eq!(told(&pane, event), expected);
        }
    }
}
