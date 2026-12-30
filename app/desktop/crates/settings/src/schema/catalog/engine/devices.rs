use crate::schema::Action;
use crate::schema::ButtonSpec;
use crate::schema::Condition;
use crate::schema::Control;
use crate::schema::ControlWidth;
use crate::schema::Heading;
use crate::schema::ListBlock;
use crate::schema::Need;
use crate::schema::Page;
use crate::schema::Row;
use crate::schema::Section;
use crate::values::Value;

pub(in crate::schema::catalog) const DEVICES: &str = "devices";
pub(in crate::schema::catalog) const ALLOW: &str = "deviceConnections";
pub(in crate::schema::catalog) const ADDRESS: &str = "deviceListenAddress";
pub(in crate::schema::catalog) const LISTENING: &str = "deviceListening";
pub(in crate::schema::catalog) const FAILURE: &str = "deviceConnectionsError";
const ADD: &str = "devices.add";

pub(super) fn page() -> Page {
    Page::new(DEVICES, "Devices", "device-mobile")
        .block(Heading::new(
            "Let a phone or another computer connect to this instance. Each device pairs once with a code and can be revoked here.",
        ))
        .block(connections())
        .block(
            ListBlock::new(DEVICES, "No devices paired yet.")
                .titled("Paired devices")
                .states("Loading devices…", "Couldn't load the paired devices."),
        )
        .block(Section::new("Pairing").headerless().row(pairing()))
}

fn allowed() -> Condition {
    Condition::equals(ALLOW, Value::Bool(true))
}

fn refused() -> Condition {
    Condition::equals(ALLOW, Value::Bool(false))
}

fn connections() -> Section {
    let address = Control::text("0.0.0.0:3737", ControlWidth::TextWide);
    Section::new("Device connections")
        .row(
            Row::new(ALLOW, "Allow device connections", Control::switch())
                .describe("Devices with a code can connect while this is on.")
                .describe_while((refused(), "Off. Nothing listens until you turn this on."))
                .told_by(FAILURE)
                .without_reset()
                .host_stored(),
        )
        .row(
            Row::new(LISTENING, "Listening on", Control::Readout { mono: true })
                .when(allowed())
                .host_stored(),
        )
        .row(
            Row::new(ADDRESS, "Listen address", address)
                .describe("Address and port. 0.0.0.0 listens on every network this computer is on.")
                .describe_while((allowed(), "Turn connections off to change it."))
                .frozen_while(allowed())
                .without_reset()
                .host_stored(),
        )
}

fn pairing() -> Row {
    let add = ButtonSpec::new("Add a device", Action::backend(ADD))
        .icon("plus")
        .enabled_when(allowed())
        .disabled_note("Turn on device connections first.");
    Row::new("devicePairing", "Pairing", Control::Button(add))
        .describe("Shows a one-time code to enter on the device.")
        .when(Condition::known(ALLOW))
        .needing(Need::Window)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Block;

    #[test]
    fn heading_connections_paired_devices_and_pairing_in_develop_s_order() {
        let page = page();
        let kinds: Vec<&str> = page
            .blocks
            .iter()
            .map(|block| match block {
                Block::Heading(_) => "heading",
                Block::Section(_) => "section",
                Block::List(_) => "list",
                _ => "other",
            })
            .collect();
        assert_eq!(kinds, ["heading", "section", "list", "section"]);
    }

    #[test]
    fn the_connection_rows_say_what_the_switch_means_and_freeze_the_address_while_on() {
        let cases = [
            (
                ALLOW,
                (refused(), "Off. Nothing listens until you turn this on."),
                None,
            ),
            (
                ADDRESS,
                (allowed(), "Turn connections off to change it."),
                Some(allowed()),
            ),
        ];
        let section = connections();
        for (key, (rule, text), frozen) in cases {
            let row = section.rows().iter().find(|row| row.key().as_str() == key);
            let row = row.expect("the row is on the page");
            let words = row
                .worded
                .as_ref()
                .map(|(rule, text)| (rule, text.as_str()));
            assert_eq!(words, Some((&rule, text)), "{key}");
            assert_eq!(row.frozen, frozen, "{key}");
            assert_eq!(row.when, None, "{key}: shown either way");
        }
    }

    #[test]
    fn nothing_is_claimed_or_changed_until_the_host_has_been_read() {
        let schema = crate::default_schema().unwrap();
        let snapshot = crate::Snapshot::default();
        let mut state = crate::State::new(schema, snapshot, None, chord::Primary::Control);
        let (section, add) = (connections(), pairing());
        let switch = &section.rows()[0];
        assert!(!state.row_enabled(switch));
        assert_eq!(state.toggle(switch), None);
        assert_eq!(
            state.description(switch),
            Some("Devices with a code can connect while this is on.")
        );
        assert!(!state.row_visible(&add));
        state.remote_changed(&crate::Key::new(ALLOW), Value::Bool(false));
        assert!(state.row_enabled(switch));
        assert_eq!(
            state.description(switch),
            Some("Off. Nothing listens until you turn this on.")
        );
        assert!(state.row_visible(&add));
    }

    #[test]
    fn a_device_can_be_added_only_while_connections_are_allowed() {
        let Control::Button(add) = pairing().control().clone() else {
            panic!("the pairing row holds a button");
        };
        assert_eq!(add.enabled, Some(allowed()));
        assert!(add.disabled_note.is_some());
    }

    #[test]
    fn the_engine_s_own_sentence_stands_under_the_switch_until_it_listens() {
        let schema = crate::default_schema().unwrap();
        let snapshot = crate::Snapshot::default();
        let mut state = crate::State::new(schema, snapshot, None, chord::Primary::Control);
        let section = connections();
        let switch = &section.rows()[0];
        state.remote_changed(&crate::Key::new(ALLOW), Value::Bool(false));
        let taken = Value::Text("the port is taken".into());
        state.remote_changed(&crate::Key::new(FAILURE), taken);
        assert_eq!(state.description(switch), Some("the port is taken"));
        state.remote_changed(&crate::Key::new(FAILURE), Value::Text(String::new()));
        assert_eq!(
            state.description(switch),
            Some("Off. Nothing listens until you turn this on.")
        );
    }
}
