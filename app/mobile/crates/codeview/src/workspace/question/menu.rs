use sheet::{Entry, Frame, Group, Request, Role};

pub(crate) fn plain_menu(
    id: String,
    anchor: Frame,
    named: impl Iterator<Item = (&'static str, &'static str)>,
) -> Request {
    let group = Group {
        title: None,
        entries: named.map(entry).collect(),
    };
    Request::Menu {
        id,
        anchor,
        groups: vec![group],
    }
}

fn entry((id, title): (&str, &str)) -> Entry {
    Entry {
        id: id.to_owned(),
        title: title.to_owned(),
        detail: None,
        icon: None,
        role: Role::Plain,
        enabled: true,
        groups: Vec::new(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_name_is_an_entry_that_can_be_picked() {
        let entry = entry(("copy", "Copy"));
        assert_eq!((entry.id.as_str(), entry.title.as_str()), ("copy", "Copy"));
        assert!(entry.enabled);
    }
}
