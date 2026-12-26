use ui::IconName;

pub(crate) fn action_icon(name: &str) -> Option<IconName> {
    IconName::in_weight("bold", name).or_else(|| IconName::named(name))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn known_manifest_icons_resolve_and_unknown_ones_do_not() {
        let cases = [
            ("x", Some(IconName::XBold)),
            ("link-break", Some(IconName::LinkBreakBold)),
            ("arrow-clockwise", Some(IconName::ArrowClockwiseBold)),
            ("download-simple", Some(IconName::DownloadSimpleBold)),
            ("trash", Some(IconName::Trash)),
            ("lock-open", Some(IconName::LockOpen)),
            ("sparkle", None),
            ("", None),
        ];
        for (name, expected) in cases {
            assert_eq!(action_icon(name), expected, "{name}");
        }
    }
}
