use sidebar::{Row, RowKind};

use crate::model::live::Entities;
use crate::model::sidebar::rows::appearance::look::{
    activity_of, attention_of, title_of, titling_of,
};

pub(crate) fn of(
    store: &Entities,
    chat: &str,
) -> Option<Row> {
    let record = store.threads.get(chat)?;
    let mut row = Row::new(chat, RowKind::Chat, 0, title_of(&record.title));
    row.titling = titling_of(&record.title);
    row.activity = activity_of(Some(record));
    row.attention = attention_of(Some(record));
    row.made.clone_from(&record.created_at);
    Some(row)
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use serde_json::json;
    use sidebar::{Activity, Titling};

    use super::*;
    use crate::model::sidebar::rows::appearance::look::UNTITLED_CHAT;

    fn store() -> Entities {
        let mut store = Entities::default();
        let rows = [
            (
                "thread",
                "owner",
                json!({"thread": "owner", "state": "running"}),
            ),
            (
                "thread",
                "thread",
                json!({"thread": "thread", "title": "Perf"}),
            ),
        ];
        for (kind, id, data) in rows {
            store.apply(entity(kind, id, data));
        }
        store
    }

    fn entity(
        kind: &str,
        id: &str,
        data: serde_json::Value,
    ) -> Frame {
        Frame::Entity {
            scope: "spaces".into(),
            kind: kind.into(),
            id: id.into(),
            v: 1,
            data: Some(data),
            gone: false,
        }
    }

    type Seen = (RowKind, String, Titling, Activity);

    fn seen(row: Row) -> Seen {
        (row.kind, row.label, row.titling, row.activity)
    }

    #[test]
    fn a_chat_reads_its_title_and_whether_its_turn_runs() {
        let store = store();
        let cases: [(&str, Option<Seen>); 3] = [
            (
                "thread",
                Some((RowKind::Chat, "Perf".into(), Titling::Final, Activity::Idle)),
            ),
            (
                "owner",
                Some((
                    RowKind::Chat,
                    UNTITLED_CHAT.into(),
                    Titling::Provisional,
                    Activity::Working,
                )),
            ),
            ("missing", None),
        ];
        for (chat, expected) in cases {
            assert_eq!(of(&store, chat).map(seen), expected, "{chat}");
        }
    }
}
