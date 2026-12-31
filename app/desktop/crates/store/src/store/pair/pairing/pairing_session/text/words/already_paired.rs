use crate::model::live::HostNotes;
use crate::model::live::HostSpec;
use crate::model::live::Hub;

const REMEDY: &str = "Remove it in Settings → Hosts to pair it again.";

pub(crate) fn reason(
    (hub, notes): (&Hub, &HostNotes),
    (endpoint, fingerprint): (&str, &str),
) -> Option<String> {
    let at_address = listed(hub, |spec| spec.endpoint.as_deref() == Some(endpoint));
    if let Some(name) = at_address {
        return Some(format!(
            "This address is already paired as {name}. {REMEDY}"
        ));
    }
    let mut noted = notes.all().into_iter();
    let (id, note) =
        noted.find(|(_, note)| !fingerprint.is_empty() && note.fingerprint == fingerprint)?;
    let name = listed(hub, |spec| spec.id == id).unwrap_or(note.name);
    Some(format!("This host is already paired as {name}. {REMEDY}"))
}

fn listed(
    hub: &Hub,
    is_meant: impl Fn(&HostSpec) -> bool,
) -> Option<String> {
    hub.read(|state| {
        let mut specs = state.hosts.iter().map(|slot| &slot.spec);
        specs
            .find(|spec| is_meant(spec))
            .map(|spec| spec.name.clone())
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::Note;
    use crate::test_support::{notes, state};

    #[test]
    fn a_known_address_or_a_known_fingerprint_is_already_paired() {
        let (mut state, _) = state();
        state.hosts[0].spec.endpoint = Some("box:3737".into());
        state.hosts[0].spec.name = "Lab".into();
        let hub = Hub::new(state, std::sync::Arc::new(|| {}));
        let notes = notes();
        let note = Note {
            name: "Den".into(),
            client_id: "c".into(),
            fingerprint: "aa".into(),
        };
        let unnamed = Note {
            fingerprint: "cc".into(),
            ..Note::default()
        };
        notes.put("den", note).unwrap();
        notes.put("local", unnamed).unwrap();
        let parts = (&*hub, &notes);
        let by_address = reason(parts, ("box:3737", "zz")).unwrap();
        assert!(by_address.contains("already paired as Lab"));
        let by_print = reason(parts, ("other:1", "aa")).unwrap();
        assert!(by_print.contains("already paired as Den"));
        let as_listed = reason(parts, ("other:1", "cc")).unwrap();
        assert!(as_listed.contains("already paired as Lab"), "{as_listed}");
        assert_eq!(reason(parts, ("other:1", "bb")), None);
        assert_eq!(reason(parts, ("other:1", "")), None);
    }
}
