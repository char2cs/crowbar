use ui::IconName;

pub(in crate::panels::chats::parts::row_cluster) fn action_icon(name: &str) -> Option<IconName> {
    match name {
        "x" => Some(IconName::XBold),
        "link-break" => Some(IconName::LinkBreakBold),
        "arrow-clockwise" => Some(IconName::ArrowClockwiseBold),
        "arrow-elbow-down-right" => Some(IconName::ArrowElbowDownRightBold),
        "dots-three" => Some(IconName::DotsThreeBold),
        "plus" => Some(IconName::PlusBold),
        "upload" => Some(IconName::Upload),
        "link" => Some(IconName::Link),
        "check" => Some(IconName::CheckBold),
        "trash" => Some(IconName::Trash),
        "lock" => Some(IconName::Lock),
        "lock-open" => Some(IconName::LockOpen),
        _ => None,
    }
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
            ("sparkle", None),
            ("", None),
        ];
        for (name, expected) in cases {
            assert_eq!(action_icon(name), expected, "{name}");
        }
    }
}
