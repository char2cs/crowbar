use protocol::PaneId;

use crate::panes::strip::ide::tab::tab_looks::tab_look;
use crate::panes::strip::tracking::dirty::titles::Titles;

pub(super) fn names_of(
    panes: &[PaneId],
    known: (&layout::Layout, &Titles),
) -> Vec<String> {
    panes.iter().map(|pane| name_of(pane, known)).collect()
}

fn name_of(
    pane: &PaneId,
    (layout, titles): (&layout::Layout, &Titles),
) -> String {
    let title = titles.get(pane).map(|title| title.to_string());
    let Some(instance) = layout.pane(pane) else {
        return title.unwrap_or_else(|| pane.to_string());
    };
    tab_look(instance, title.as_deref()).label.to_string()
}

#[cfg(test)]
mod tests {
    use protocol::PaneTitle;

    use super::*;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;

    #[test]
    fn a_pane_is_named_as_its_tab_is_and_by_its_id_when_it_has_no_tab() {
        let mut layout = layout::Layout::default();
        let serials = crate::panes::surface::kinds::core::serials::Serials::above(&layout);
        let params = crate::panes::surface::kinds::core::core_panes::chat_params("c1").unwrap();
        let chat = (
            crate::panes::surface::kinds::core::core_panes::chat_type().unwrap(),
            params,
        );
        let opened = crate::panes::surface::kinds::host::pane_opener::open_view_commands;
        for command in opened(&layout, "", chat, &serials).unwrap() {
            layout.apply(command).unwrap();
        }
        let file = PaneSpec::editor("c1", "src/pricing.ts").unwrap();
        for command in file.open_beside_host(&layout, &serials).unwrap() {
            layout.apply(command).unwrap();
        }
        let editor = layout.tabs()[0].pane_ids()[1].clone();
        let titles = Titles::default();
        let (titled, gone) = (PaneId::new("p7").unwrap(), PaneId::new("p8").unwrap());
        titles.set(titled.clone(), PaneTitle::new("a.rs").unwrap());
        let names = names_of(&[editor, titled, gone], (&layout, &titles));
        assert_eq!(names, ["pricing.ts", "a.rs", "p8"]);
    }
}
