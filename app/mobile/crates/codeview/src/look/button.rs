use sheet::{Button, Role};

pub(crate) const CANCEL: &str = "cancel";
pub(crate) const AGREE: &str = "agree";

pub(crate) fn button(
    id: &str,
    title: &str,
    role: Role,
) -> Button {
    Button {
        id: id.to_owned(),
        title: title.to_owned(),
        role,
        enabled: true,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_button_can_be_pressed() {
        let button = button(AGREE, "Save", Role::Main);
        assert_eq!((button.id.as_str(), button.title.as_str()), (AGREE, "Save"));
        assert!(button.enabled);
    }
}
