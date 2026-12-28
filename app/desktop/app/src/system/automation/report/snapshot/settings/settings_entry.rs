use serde::Serialize;
use settingsview::Shown;

use crate::system::automation::report::snapshot::settings::setting_group::SettingGroup;
use crate::system::automation::report::snapshot::settings::setting_row::SettingRow;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct SettingsEntry {
    page: String,
    search: String,
    rows: Vec<SettingRow>,
    cards: Vec<SettingGroup>,
    #[serde(skip_serializing_if = "Option::is_none")]
    dialog: Option<SettingGroup>,
}

impl SettingsEntry {
    pub(crate) fn of(shown: Shown) -> Self {
        Self {
            page: shown.page,
            search: shown.search,
            rows: SettingRow::listed(shown.rows),
            cards: shown.cards.into_iter().map(SettingGroup::of).collect(),
            dialog: shown.dialog.map(SettingGroup::of),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use gpui::TestAppContext;
    use serde_json::{Value, json};
    use settingsview::{ShownGroup, ShownRow};

    use super::*;
    use crate::shell::shell_view::test_support::{Opened, connected};
    use crate::system::automation::drive::outcome::Outcome;
    use crate::system::automation::input::pointer::click::Click;
    use crate::system::automation::input::pointer::click_button::ClickButton;
    use crate::system::automation::input::pointer::mouse;
    use crate::system::automation::report::snapshot::of_window;

    const ASKED: [&str; 6] = [
        "mcp",
        "secret",
        "agents:start",
        "fs:read-write",
        "net:example.test",
        "process:echo",
    ];
    const CONTRIBUTED: &str = r#"{"extensions":[{"id":"workflow","name":"Workflow"}]}"#;
    const LISTED: &str = concat!(
        r#"{"extensions":[{"id":"workflow","name":"Workflow","desired":"enabled","state":"running"}],"#,
        r#""safeMode":{"active":false,"blamed":[]}}"#,
    );
    const TOOLS: &str = "Give agents its tools";
    const PERMISSIONS: &str = "record-action-workflow-permissions";
    const REVOKE: &str = "record-action-mcp-revoke";
    const APPROVE: &str = "record-action-mcp-approve";
    const DONE: &str = "settings-permissions-done";

    type Said = (&'static str, &'static str);
    type Step = (&'static str, Said, Option<Said>);

    const APPROVED: Said = ("All 6 approved", "Approved Dec 1, 2026");
    const MISSING: Said = ("1 needs your approval", TOOLS);

    const STEPS: [Step; 5] = [
        ("rail-extension-workflow", APPROVED, None),
        (PERMISSIONS, APPROVED, Some(("", REVOKE))),
        (REVOKE, MISSING, Some(("Needs approval", APPROVE))),
        (APPROVE, APPROVED, Some(("", REVOKE))),
        (DONE, APPROVED, None),
    ];

    struct Driven {
        opened: Opened,
        daemon: Arc<FakeDaemon>,
    }

    fn font_size() -> ShownRow {
        ShownRow {
            key: "font.size".into(),
            label: "Font size".into(),
            value: "15".into(),
        }
    }

    fn about() -> ShownGroup {
        ShownGroup {
            title: "About".into(),
            rows: Vec::new(),
        }
    }

    #[test]
    fn the_shown_page_serialises_with_its_search_and_rows() {
        let entry = SettingsEntry::of(Shown {
            page: "appearance".into(),
            search: "fo".into(),
            rows: vec![font_size()],
            cards: vec![about()],
            dialog: None,
        });
        assert_eq!(
            serde_json::to_string(&entry).unwrap(),
            r#"{"page":"appearance","search":"fo","rows":[{"key":"font.size","label":"Font size","value":"15"}],"cards":[{"title":"About","rows":[]}]}"#
        );
    }

    fn approved(capability: &str) -> Value {
        json!({
            "extension": "workflow",
            "capability": capability,
            "state": "approved",
            "basis": "approve",
            "decidedAt": "2026-12-01T12:00:00Z",
        })
    }

    fn driven(cx: &mut TestAppContext) -> Driven {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", "/v1/extensions/contributions", CONTRIBUTED);
        daemon.ok("GET", "/v1/extensions", LISTED);
        let grants = json!(ASKED.map(approved)).to_string();
        daemon.ok("GET", "/v1/permissions", &grants);
        daemon.ok("GET", "/v1/settings", "[]");
        daemon.ok("DELETE", "/v1/permissions/workflow:mcp", "{}");
        daemon.ok("POST", "/v1/permissions", "{}");
        let opened = connected(cx, &daemon);
        Driven { opened, daemon }
    }

    fn click(
        cx: &mut TestAppContext,
        driven: &mut Driven,
        target: &str,
    ) {
        let window = cx.update(|cx| cx.windows()[0]);
        let click = Click {
            target: target.to_owned(),
            button: ClickButton::Left,
            count: None,
        };
        let outcome = cx.update(|cx| mouse::click(window, &click, cx));
        assert_eq!(outcome, Outcome::Done, "{target}");
        let sent = driven.opened.streams.spawn(async {});
        driven.opened.streams.block_on(sent).unwrap();
        cx.run_until_parked();
    }

    fn reported(cx: &mut TestAppContext) -> Value {
        let window = cx.update(|cx| cx.windows()[0]);
        let taken = cx.update(|cx| of_window(window, cx)).unwrap();
        serde_json::to_value(taken).unwrap()
    }

    fn row(
        key: &str,
        (label, value): (&str, &str),
    ) -> Value {
        json!({"key": key, "label": label, "value": value})
    }

    fn found(
        rows: &Value,
        key: &str,
    ) -> Option<Value> {
        let mut rows = rows.as_array()?.iter();
        rows.find(|row| row["key"] == key).cloned()
    }

    fn offered(snapshot: &Value) -> Vec<&str> {
        let targets = snapshot["targets"].as_array().unwrap().iter();
        let targets = targets.filter_map(Value::as_str);
        targets
            .filter(|target| [REVOKE, APPROVE].contains(target))
            .collect()
    }

    fn decided(driven: &Driven) -> Vec<Value> {
        let seen = driven.daemon.seen().into_iter();
        seen.filter(|seen| seen.method != "GET")
            .map(|seen| json!([seen.method, seen.path, seen.body]))
            .collect()
    }

    #[gpui::test]
    fn a_permission_is_revoked_and_approved_again_in_the_dialog_the_page_opens(
        cx: &mut TestAppContext
    ) {
        let mut driven = driven(cx);
        click(cx, &mut driven, "sidebar-settings");
        for (target, said, dialog) in STEPS {
            click(cx, &mut driven, target);
            let shown = reported(cx);
            let settings = &shown["settings"];
            let title = dialog.map(|_| "Workflow permissions");
            let mcp = dialog.map(|(value, _)| row("mcp", (TOOLS, value)));
            let action: Vec<&str> = dialog.iter().map(|(_, action)| *action).collect();
            assert_eq!(settings["page"], "extension-workflow", "{target}");
            assert_eq!(settings["dialog"]["title"].as_str(), title, "{target}");
            assert_eq!(found(&settings["dialog"]["rows"], "mcp"), mcp, "{target}");
            assert_eq!(offered(&shown), action, "{target}");
            let page = found(&settings["rows"], "workflow");
            assert_eq!(page, Some(row("workflow", said)), "{target}");
        }
        let mcp = json!({"extension": "workflow", "grant": "mcp"});
        assert_eq!(
            decided(&driven),
            [
                json!(["DELETE", "/v1/permissions/workflow:mcp", null]),
                json!(["POST", "/v1/permissions", mcp]),
            ]
        );
    }
}
