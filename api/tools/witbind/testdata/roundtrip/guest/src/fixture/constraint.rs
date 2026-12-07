use crate::crowbar::extension::types::{ConstrainedOp, Constraint, Effect};

pub fn all() -> Vec<Constraint> {
    vec![
        Constraint {
            on: ConstrainedOp::Move,
            effect: Effect::Deny,
            reason: "r".into(),
            then: Some("t".into()),
        },
        Constraint {
            on: ConstrainedOp::FileWrite,
            effect: Effect::Run,
            reason: "r2".into(),
            then: None,
        },
    ]
}
