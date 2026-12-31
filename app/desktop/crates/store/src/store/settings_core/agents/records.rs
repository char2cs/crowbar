use daemonapi::Switch;
use serde_json::{Value, json};
use settings::{AGENT_ENABLED, AGENT_TOOLS, Confirm, Record, RecordAction, RecordFlag, Records};

use crate::model::live::fleet::catalog;
use crate::model::live::{Provider, id_words};
use crate::store::settings_core::agents::artwork;
use crate::store::settings_core::agents::descriptor::descriptor_fact::finding_line;
use crate::store::settings_core::agents::descriptor::descriptor_report::{DescriptorReport, ERROR};
use crate::store::settings_core::{SettingsCore, locked};

pub(crate) const REMOVE: &str = "remove";
const ICON: &str = "robot";
const DEFAULT: &str = "Default";
const CUSTOM: &str = "Custom";

fn of(
    (providers, reports): (&[Provider], &[DescriptorReport]),
    host: &str,
) -> Vec<Record> {
    let first = catalog::pick(providers).map(|provider| provider.id.as_str());
    let agents = providers
        .iter()
        .map(|provider| agent(provider, first, host));
    let known = |report: &DescriptorReport| providers.iter().any(|held| held.id == report.id);
    let blocked = reports
        .iter()
        .filter(|report| report.custom.is_on() && !known(report))
        .filter_map(|report| blocked(report, host));
    agents.chain(blocked).collect()
}

fn agent(
    provider: &Provider,
    first: Option<&str>,
    host: &str,
) -> Record {
    let tools = provider
        .takes_tools()
        .then(|| flag((AGENT_TOOLS, "Tools"), provider.mcp_enabled));
    let record = drawn(Record::new(provider.id.as_str(), provider.name()), provider);
    let record = tools
        .into_iter()
        .fold(record, Record::flag)
        .flag(flag((AGENT_ENABLED, "Enabled"), provider.enabled))
        .movable();
    let opens = (first == Some(provider.id.as_str())).then_some(DEFAULT);
    let record = opens.into_iter().fold(record, Record::tag);
    match provider.custom {
        Switch::On => removable(record, host),
        Switch::Off => record,
    }
}

fn blocked(
    report: &DescriptorReport,
    host: &str,
) -> Option<Record> {
    let mut findings = report.findings.iter();
    let first = findings.find(|finding| finding.severity == ERROR)?;
    let record = Record::new(report.id.as_str(), id_words(&report.id))
        .icon(ICON)
        .line(finding_line(first).wrapping());
    Some(removable(record, host))
}

fn removable(
    record: Record,
    host: &str,
) -> Record {
    let confirm = Confirm::new(
        format!("Remove {}?", record.title()),
        format!(
            "Its descriptor is deleted from {host}. The CLI itself stays installed. Chats that used it stay readable, but can't continue."
        ),
        "Remove",
    );
    record
        .tag(CUSTOM)
        .action(RecordAction::text(REMOVE, "Remove").confirm(confirm))
}

fn drawn(
    record: Record,
    provider: &Provider,
) -> Record {
    match artwork::vetted(&provider.icon) {
        Some(markup) => record.artwork(markup),
        None => record.icon(ICON),
    }
}

fn flag(
    (id, label): (&str, &str),
    switch: Switch,
) -> RecordFlag {
    let flag = RecordFlag::new(id, label);
    match switch {
        Switch::On => flag.on(),
        Switch::Off => flag,
    }
}

pub(crate) fn preferences(providers: &[Provider]) -> Value {
    let list: Vec<Value> = providers
        .iter()
        .map(|provider| json!({"id": provider.id, "disabled": !provider.enabled.is_on(), "mcpDisabled": !provider.mcp_enabled.is_on()}))
        .collect();
    json!({"providers": list})
}

impl SettingsCore {
    pub(crate) fn agent_records(&self) -> Records {
        let host = self.engine_place();
        let reports = locked(&self.descriptors);
        let checked = reports.ready().map_or_default(Vec::as_slice);
        locked(&self.agents).records(|all| of((all, checked), &host))
    }
}

#[cfg(test)]
mod tests {
    use settings::{Line, Tone};

    use super::*;

    fn provider(
        id: &str,
        enabled: Switch,
    ) -> Provider {
        Provider {
            id: id.into(),
            enabled,
            mcp_enabled: Switch::On,
            connected: Switch::On,
            ..Provider::default()
        }
    }

    fn custom(id: &str) -> Provider {
        Provider {
            custom: Switch::On,
            display_name: "In-house agent".into(),
            ..provider(id, Switch::On)
        }
    }

    fn reports(json: &str) -> Vec<DescriptorReport> {
        serde_json::from_str(json).unwrap()
    }

    type Tagged<'a> = (&'a str, Vec<&'a str>, bool);

    fn tagged(records: &[Record]) -> Vec<Tagged<'_>> {
        records
            .iter()
            .map(|record| {
                let held = record.tags().iter().map(String::as_str).collect();
                (record.id(), held, record.offered_action().is_some())
            })
            .collect()
    }

    fn each_provider_is_a_movable_record_and_the_body_lists_what_is_off() {
        let all = [provider("a", Switch::On), provider("b", Switch::Off)];
        let records = of((&all, &[]), "This Mac");
        assert!(records.iter().all(Record::is_movable));
        assert!(
            records.iter().all(|record| record.lines().is_empty()),
            "a provider row shows its name only"
        );
        let columns: Vec<&str> = records[0].flags().iter().map(RecordFlag::label).collect();
        assert_eq!(columns, ["Tools", "Enabled"]);
        assert_eq!(
            preferences(&all),
            json!({"providers": [
                {"id": "a", "disabled": false, "mcpDisabled": false},
                {"id": "b", "disabled": true, "mcpDisabled": false},
            ]})
        );
    }

    fn the_agent_a_new_chat_opens_is_the_default_and_only_a_custom_one_can_be_removed() {
        let missing = Provider {
            connected: Switch::Off,
            ..provider("missing", Switch::On)
        };
        let all = [
            provider("off", Switch::Off),
            missing,
            custom("mine"),
            provider("b", Switch::On),
        ];
        assert_eq!(
            tagged(&of((&all, &[]), "This Mac")),
            [
                ("off", vec![], false),
                ("missing", vec![], false),
                ("mine", vec!["Default", "Custom"], true),
                ("b", vec![], false),
            ]
        );
    }

    fn an_agent_that_takes_no_tools_has_no_switch_for_them_and_keeps_its_preference() {
        let without = |mcp_enabled| Provider {
            mcp_supported: Some(false),
            mcp_enabled,
            ..provider("bare", Switch::On)
        };
        let all = [without(Switch::On), provider("full", Switch::On)];
        let records = of((&all, &[]), "This Mac");
        let columns = |record: &Record| -> Vec<String> {
            let flags = record.flags().iter();
            flags.map(|flag| flag.label().to_owned()).collect()
        };
        assert_eq!(columns(&records[0]), ["Enabled"]);
        assert_eq!(columns(&records[1]), ["Tools", "Enabled"]);
        assert!(records[0].is_movable());
        for (held, disabled) in [(Switch::On, false), (Switch::Off, true)] {
            let body =
                json!({"providers": [{"id": "bare", "disabled": false, "mcpDisabled": disabled}]});
            assert_eq!(
                preferences(&[without(held)]),
                body,
                "sent back as it was read"
            );
        }
    }

    fn removing_asks_first_and_names_the_host_the_descriptor_leaves() {
        let records = of((&[custom("mine")], &[]), "build-box");
        let asked = records[0]
            .offered_action()
            .and_then(RecordAction::confirmation);
        let question = Confirm::new(
            "Remove In-house agent?",
            "Its descriptor is deleted from build-box. The CLI itself stays installed. Chats that used it stay readable, but can't continue.",
            "Remove",
        );
        assert_eq!(asked, Some(&question));
    }

    fn a_blocked_custom_descriptor_keeps_a_row_of_its_own_and_no_other_report_does() {
        let error = r#"{"rule":"r","severity":"error","path":"models","line":12,"message":"m"}"#;
        let warning = r#"{"rule":"r","severity":"warning","message":"w"}"#;
        let checked = reports(&format!(
            r#"[{{"id":"a","custom":true,"findings":[{error}]}},{{"id":"mine","custom":true,"findings":[{warning},{error}]}},{{"id":"fine","custom":true}},{{"id":"shipped","findings":[{error}]}}]"#
        ));
        let records = of((&[provider("a", Switch::On)], &checked), "This Mac");
        assert_eq!(
            tagged(&records),
            [
                ("a", vec!["Default"], false),
                ("mine", vec!["Custom"], true)
            ]
        );
        let row = &records[1];
        let why = Line::plain("models, line 12: m")
            .aside("r")
            .toned(Tone::Error)
            .wrapping();
        assert_eq!((row.title(), row.lines()), ("Mine", [why].as_slice()));
        assert!(row.flags().is_empty() && !row.is_movable());
    }
    const CASES: [fn(); 5] = [
        an_agent_that_takes_no_tools_has_no_switch_for_them_and_keeps_its_preference,
        each_provider_is_a_movable_record_and_the_body_lists_what_is_off,
        the_agent_a_new_chat_opens_is_the_default_and_only_a_custom_one_can_be_removed,
        removing_asks_first_and_names_the_host_the_descriptor_leaves,
        a_blocked_custom_descriptor_keeps_a_row_of_its_own_and_no_other_report_does,
    ];

    #[test]
    fn the_agents_are_listed_with_what_can_be_done_to_each() {
        for case in CASES {
            case();
        }
    }
}
