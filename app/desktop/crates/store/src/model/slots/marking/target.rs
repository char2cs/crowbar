use crate::slots::marking::target_kind::TargetKind;

#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct Target {
    pub kind: TargetKind,
    pub id: String,
}

impl Target {
    pub fn new(
        kind: TargetKind,
        id: &str,
    ) -> Self {
        Self {
            kind,
            id: id.to_owned(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_target_is_ordered_by_kind_then_id() {
        let mut targets = [
            Target::new(TargetKind::Thread, "a"),
            Target::new(TargetKind::Folder, "b"),
            Target::new(TargetKind::Folder, "a"),
        ];
        targets.sort();
        let ordered: Vec<_> = targets
            .iter()
            .map(|target| (target.kind, target.id.as_str()))
            .collect();
        assert_eq!(
            ordered,
            [
                (TargetKind::Folder, "a"),
                (TargetKind::Folder, "b"),
                (TargetKind::Thread, "a")
            ]
        );
    }
}
