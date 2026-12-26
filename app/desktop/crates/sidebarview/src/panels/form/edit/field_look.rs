use sidebar::Editing;
use ui::TextInputStyle;

pub(crate) fn of(editing: &Editing) -> TextInputStyle {
    match editing {
        Editing::RenamingFile(_) | Editing::Creating { .. } => TextInputStyle::Outlined,
        _ => TextInputStyle::Bare,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::RowId;

    use super::*;

    #[test]
    fn a_row_rename_is_bare() {
        let row = RowId::from("chat");
        assert_eq!(of(&Editing::Renaming(row)), TextInputStyle::Bare);
    }

    #[test]
    fn a_file_name_is_typed_in_a_framed_field_as_develop_s_files_tree() {
        let renaming = Editing::RenamingFile("README.md".into());
        assert_eq!(of(&renaming), TextInputStyle::Outlined);
    }
}
