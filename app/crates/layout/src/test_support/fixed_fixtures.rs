use protocol::PaneId;

use crate::error::Error;
use crate::ide::pane_group::PaneGroup;
use crate::layout::Layout;
use crate::layout::command::Command;
use crate::test_support::group_fixtures::{apply, fixture};
use crate::test_support::tab_fixtures::id;

pub(crate) fn fix(name: &str) -> Command {
    Command::FixPane { pane: id(name) }
}

pub(crate) fn with_fixed_b() -> Layout {
    let mut layout = fixture();
    apply(&mut layout, fix("b"));
    layout
}

pub(crate) fn group_of<'a>(
    layout: &'a Layout,
    name: &str,
) -> &'a PaneGroup {
    let pane = id(name);
    layout.tab_of(&pane).unwrap().group_of(&pane).unwrap()
}

pub(crate) fn marked_strip(group: &PaneGroup) -> String {
    let written = |pane: &PaneId| match (group.fixed() == Some(pane), group.is_pinned(pane)) {
        (true, _) => format!("={pane}"),
        (false, true) => format!("[{pane}]"),
        (false, false) => pane.to_string(),
    };
    group
        .tabs()
        .iter()
        .map(written)
        .collect::<Vec<_>>()
        .join(" ")
}

pub(crate) fn strip(layout: &Layout) -> String {
    marked_strip(group_of(layout, "A"))
}

pub(crate) fn refuses_to_move_fixed_b(
    command: Command,
    name: &str,
) {
    let mut layout = with_fixed_b();
    let before = layout.clone();
    let refused = Err(Error::Fixed(id("b")));
    assert_eq!(layout.apply(command), refused, "{name}");
    assert_eq!(layout, before, "{name}: unchanged");
}
