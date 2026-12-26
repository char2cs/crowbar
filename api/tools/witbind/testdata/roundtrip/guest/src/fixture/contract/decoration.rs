use crate::crowbar::extension::types::{
    ActionState, Badge, Chip, Decoration, Notice, Segment, Subtitle, Tone,
};

fn segment(text: &str, tone: Tone, mono: bool) -> Segment {
    Segment {
        text: text.into(),
        tone,
        mono,
    }
}

fn action_state(id: &str, enabled: bool, checked: Option<bool>) -> ActionState {
    ActionState {
        id: id.into(),
        enabled,
        checked,
        label: checked.map(|_| "label".into()),
        tooltip: None,
        params: Vec::new(),
    }
}

pub fn all() -> Vec<Decoration> {
    vec![
        Decoration::Subtitle(Subtitle {
            segments: vec![
                segment("a", Tone::Positive, true),
                segment("b", Tone::Muted, false),
            ],
            priority: -5,
        }),
        Decoration::Badge(Badge {
            icon: Some("i".into()),
            text: None,
            tone: Tone::Negative,
            tooltip: Some("tip".into()),
            lead: true,
            compact: false,
        }),
        Decoration::Chip(Chip {
            icon: None,
            segments: vec![segment("c", Tone::Neutral, false)],
            tooltip: None,
            action: Some("act".into()),
        }),
        Decoration::Notice(Notice {
            text: "n".into(),
            tone: Tone::Warning,
            action: None,
            turn_id: Some("turn".into()),
            params: vec![("p".into(), "q".into())],
        }),
        Decoration::Actions(vec![
            action_state("one", true, Some(false)),
            action_state("two", false, None),
        ]),
    ]
}

pub const TONES: [Tone; 6] = [
    Tone::Neutral,
    Tone::Muted,
    Tone::Positive,
    Tone::Negative,
    Tone::Warning,
    Tone::Accent,
];
