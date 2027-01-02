use protocol::{ConfirmWish, MenuWish, NameWish, Wish, WishAnchor, WishEntry};
use sheet::{Alert, Button, Field, Frame, Request, Sheet};

use crate::phone::swift::alike::alike;

type Said = serde_json::Result<Request>;

pub fn wish(
    id: &str,
    wished: &Wish,
    placed: impl FnOnce(WishAnchor) -> Frame,
) -> Said {
    match wished {
        Wish::Models(_) | Wish::Add(_) | Wish::Places(_) => show(id, wished),
        Wish::Menu(asked) => menu(id, asked, placed(asked.anchor)),
        Wish::Name(asked) => name(id, asked),
        Wish::Confirm(asked) => confirm(id, asked),
    }
}

pub fn changed_wish(
    id: &str,
    wished: &Wish,
) -> Option<Said> {
    if !is_sheet(wished) {
        return None;
    }
    let (id, sheet) = (id.to_owned(), alike::<Sheet>(wished));
    Some(sheet.map(|sheet| Request::Change { id, sheet }))
}

#[must_use]
pub fn is_sheet(wished: &Wish) -> bool {
    matches!(wished, Wish::Models(_) | Wish::Add(_) | Wish::Places(_))
}

fn show(
    id: &str,
    wished: &Wish,
) -> Said {
    let (id, sheet) = (id.to_owned(), alike(wished)?);
    Ok(Request::Show { id, sheet })
}

fn menu(
    id: &str,
    asked: &MenuWish,
    anchor: Frame,
) -> Said {
    let (id, groups) = (id.to_owned(), alike(&asked.groups)?);
    Ok(Request::Menu { id, anchor, groups })
}

fn name(
    id: &str,
    asked: &NameWish,
) -> Said {
    let field = Field {
        text: asked.text.clone(),
        placeholder: asked.placeholder.clone(),
    };
    Ok(Request::Alert(Alert {
        id: id.to_owned(),
        title: asked.title.clone(),
        message: asked.message.clone(),
        field: Some(field),
        buttons: buttons([&asked.cancel, &asked.accept])?,
    }))
}

fn confirm(
    id: &str,
    asked: &ConfirmWish,
) -> Said {
    Ok(Request::Alert(Alert {
        id: id.to_owned(),
        title: asked.title.clone(),
        message: asked.message.clone(),
        field: None,
        buttons: buttons([&asked.cancel, &asked.accept])?,
    }))
}

fn buttons(entries: [&WishEntry; 2]) -> serde_json::Result<Vec<Button>> {
    entries.into_iter().map(alike).collect()
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

    use super::*;

    const HERE: Frame = Frame {
        x: 10.0,
        y: 80.0,
        width: 40.0,
        height: 20.0,
    };

    fn asked(wished: Value) -> Wish {
        serde_json::from_value(wished).expect("a wish")
    }

    fn entry(
        id: &str,
        role: &str,
    ) -> Value {
        json!({ "id": id, "title": id, "role": role, "enabled": true })
    }

    fn sheets() -> [Value; 3] {
        let icon = json!({ "kind": "symbol", "name": "cube" });
        let choice = json!({ "id": "a", "title": "A", "detail": "first", "icon": icon });
        let staged = json!({
            "id": "f1", "name": "a.txt", "state": { "kind": "uploading", "percent": 40 }
        });
        let waiting = json!({ "id": "f2", "name": "b.txt", "state": { "kind": "waiting" } });
        [
            json!({
                "kind": "models", "title": "Model", "provider": "p", "model": "a",
                "providers": [{ "id": "p", "title": "P", "models": [choice] }],
                "efforts": [choice], "effort": "a", "permissions": [choice]
            }),
            json!({
                "kind": "add", "title": "Add files", "hint": "10 MB at most",
                "sources": [{ "id": "photos", "title": "Photos", "opens": "photos" }],
                "files": [staged, waiting], "attach": entry("attach", "main")
            }),
            json!({ "kind": "places", "title": "Where", "places": [choice], "chosen": "a" }),
        ]
    }

    fn without_nothing(told: Value) -> Value {
        match told {
            Value::Object(fields) => {
                let said = fields.into_iter().filter(|(_, value)| !value.is_null());
                said.map(|(key, value)| (key, without_nothing(value)))
                    .collect()
            },
            Value::Array(items) => items.into_iter().map(without_nothing).collect(),
            other => other,
        }
    }

    fn alert(said: Request) -> Alert {
        match said {
            Request::Alert(alert) => alert,
            other => panic!("{other:?}"),
        }
    }

    fn sheet_of_w(said: Request) -> Value {
        let told = serde_json::to_value(said).expect("json");
        assert_eq!(told["id"], "w");
        without_nothing(told["sheet"].clone())
    }

    #[test]
    fn a_sheet_shows_what_the_page_wishes_and_follows_its_changes() {
        for wished in sheets() {
            let shown = wish("w", &asked(wished.clone()), |_| HERE).expect("a request");
            let changed = changed_wish("w", &asked(wished.clone())).expect("it can change");
            let changed = changed.expect("a request");
            assert_eq!([shown, changed].map(sheet_of_w), [wished.clone(), wished]);
        }
    }

    #[test]
    fn a_menu_opens_where_it_was_pressed() {
        let place = json!({ "x": 1.0, "y": 2.0, "width": 3.0, "height": 4.0 });
        let groups = json!([{ "title": "Line", "entries": [entry("copy", "plain")] }]);
        let wished = asked(json!({ "kind": "menu", "anchor": place, "groups": groups }));
        let said = wish("w", &wished, |anchor| {
            assert_eq!((anchor.x, anchor.width), (1.0, 3.0));
            HERE
        });
        let told = serde_json::to_value(said.expect("a request")).expect("json");
        assert_eq!(told["anchor"]["x"], 10.0);
        assert_eq!(without_nothing(told["groups"].clone()), groups);
        assert!(changed_wish("w", &wished).is_none(), "an open menu stays");
    }

    #[test]
    fn a_name_and_a_confirm_are_asked_with_the_way_out_first() {
        let (accept, cancel) = (entry("ok", "dangerous"), entry("no", "cancel"));
        let cases = [
            (
                json!({
                    "kind": "name", "title": "Rename", "text": "old", "placeholder": "Name",
                    "accept": accept, "cancel": cancel
                }),
                Some("old"),
            ),
            (
                json!({
                    "kind": "confirm", "title": "Delete?", "message": "For good.",
                    "accept": accept, "cancel": cancel
                }),
                None,
            ),
        ];
        for (wished, text) in cases {
            let said = wish("w", &asked(wished.clone()), |_| HERE).expect("a request");
            let alert = alert(said);
            let ids: Vec<_> = alert.buttons.iter().map(|it| it.id.as_str()).collect();
            assert_eq!(ids, ["no", "ok"]);
            let filled = alert.field.as_ref().map(|field| field.text.as_str());
            assert_eq!((alert.id.as_str(), filled), ("w", text));
            assert_eq!(alert.message.as_deref(), wished["message"].as_str());
        }
    }
}
