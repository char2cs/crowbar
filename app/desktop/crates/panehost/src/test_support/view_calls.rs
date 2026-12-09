use webview::{Call, Visibility};

use crate::test_support::Fixture;

pub(crate) fn view_calls(
    f: &Fixture,
    from: usize,
) -> Vec<&'static str> {
    f.mock.calls()[from..]
        .iter()
        .filter_map(|call| match call {
            Call::SetVisibility { visibility, .. } => Some(match visibility {
                Visibility::Hidden => "hide",
                Visibility::Covered => "cover",
                Visibility::Shown => "show",
            }),
            Call::Focus { .. } => Some("focus"),
            Call::FocusParent { .. } => Some("focus_parent"),
            _ => None,
        })
        .collect()
}
