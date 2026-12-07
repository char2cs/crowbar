use crate::crowbar::extension::types::{Choice, Field, FieldKind, Footer, OptionsSource, SlotItem};

fn choice(value: &str, icon: Option<&str>, enabled: bool) -> Choice {
    Choice {
        value: value.into(),
        label: format!("label-{value}"),
        icon: icon.map(Into::into),
        enabled,
    }
}

fn bare(id: &str, kind: FieldKind) -> Field {
    Field {
        id: id.into(),
        label: id.into(),
        kind,
        required: false,
        default: None,
        placeholder: None,
        pattern: None,
        show_if: None,
    }
}

fn text_field() -> Field {
    Field {
        required: true,
        default: Some("d".into()),
        placeholder: Some("p".into()),
        pattern: Some("^a+$".into()),
        show_if: Some(("other".into(), "yes".into())),
        ..bare("name", FieldKind::Text)
    }
}

fn fixed_options() -> OptionsSource {
    OptionsSource::Fixed(vec![
        choice("a", Some("icon"), true),
        choice("b", None, false),
    ])
}

pub fn items() -> Vec<Vec<SlotItem>> {
    let fields = vec![
        text_field(),
        bare("on", FieldKind::Toggle(true)),
        bare("off", FieldKind::Toggle(false)),
        bare("one", FieldKind::Select(fixed_options())),
        bare(
            "many",
            FieldKind::Multiselect(OptionsSource::FromAction("opts".into())),
        ),
    ];
    vec![
        vec![SlotItem::Footer(Footer {
            fields,
            submit: "go".into(),
        })],
        Vec::new(),
    ]
}
