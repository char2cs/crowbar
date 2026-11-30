use gpui::SharedString;

use crate::foundation::IconName;

#[derive(Debug, Clone, PartialEq)]
pub struct TabItem {
    pub(crate) label: Option<SharedString>,
    pub(crate) icon: Option<IconName>,
    pub(crate) selected_icon: Option<IconName>,
    pub(crate) disabled: bool,
}

impl TabItem {
    pub fn text(label: impl Into<SharedString>) -> Self {
        Self {
            label: Some(label.into()),
            icon: None,
            selected_icon: None,
            disabled: false,
        }
    }

    pub fn icon(
        icon: IconName,
        selected: IconName,
    ) -> Self {
        Self {
            label: None,
            icon: Some(icon),
            selected_icon: Some(selected),
            disabled: false,
        }
    }

    #[must_use]
    pub fn with_icon(
        mut self,
        icon: IconName,
    ) -> Self {
        self.icon = Some(icon);
        self.selected_icon = Some(icon);
        self
    }

    #[must_use]
    pub fn with_label(
        mut self,
        label: impl Into<SharedString>,
    ) -> Self {
        self.label = Some(label.into());
        self
    }

    #[must_use]
    pub fn disabled(mut self) -> Self {
        self.disabled = true;
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Icons = (Option<IconName>, Option<IconName>);

    type Expect = (Option<&'static str>, Icons, bool);

    type Case = (&'static str, fn() -> TabItem, Expect);

    const CHECKS: Icons = (Some(IconName::Check), Some(IconName::Check));
    const CHATS: Icons = (Some(IconName::ChatsCircle), Some(IconName::ChatsCircleFill));

    fn chats() -> TabItem {
        TabItem::icon(IconName::ChatsCircle, IconName::ChatsCircleFill)
    }

    const CASES: &[Case] = &[
        (
            "text tabs have a label and no icon",
            || TabItem::text("Chat"),
            (Some("Chat"), (None, None), false),
        ),
        (
            "icon tabs change glyph when selected",
            chats,
            (None, CHATS, false),
        ),
        (
            "builders add an icon and disable",
            || TabItem::text("Chat").with_icon(IconName::Check).disabled(),
            (Some("Chat"), CHECKS, true),
        ),
        (
            "a labelled icon tab keeps its selected glyph",
            || chats().with_label("Chats"),
            (Some("Chats"), CHATS, false),
        ),
    ];

    #[test]
    fn constructors_and_builders_set_their_fields() {
        for &(name, build, (label, icons, disabled)) in CASES {
            let tab = build();
            assert_eq!(
                tab.label.as_ref().map(AsRef::as_ref),
                label,
                "{name}: label"
            );
            assert_eq!((tab.icon, tab.selected_icon), icons, "{name}: icons");
            assert_eq!(tab.disabled, disabled, "{name}: disabled");
        }
    }
}
