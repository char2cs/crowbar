use serde::Deserialize;

use crate::slots::marking::target::Target;
use crate::slots::marking::target_kind::TargetKind;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct TargetView {
    pub kind: String,
    pub id: String,
}

impl TargetView {
    pub(crate) fn target(&self) -> Option<Target> {
        Some(Target::new(TargetKind::parse(&self.kind)?, &self.id))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn view(kind: &str) -> TargetView {
        TargetView {
            kind: kind.to_owned(),
            id: "a.go".to_owned(),
        }
    }

    #[test]
    fn a_target_view_resolves_only_a_known_kind() {
        let cases = [
            ("file", Some(Target::new(TargetKind::File, "a.go"))),
            ("hologram", None),
        ];
        for (kind, expected) in cases {
            assert_eq!(view(kind).target(), expected, "{kind}");
        }
    }
}
