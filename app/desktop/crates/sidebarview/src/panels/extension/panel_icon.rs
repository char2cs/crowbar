use ui::IconName;

const FALLBACK: IconName = IconName::SquareSplitHorizontal;

fn in_weight(
    weight: &str,
    stem: &str,
) -> Option<IconName> {
    let path = format!("icons/{weight}/{stem}.svg");
    IconName::ALL
        .iter()
        .copied()
        .find(|icon| icon.path() == path)
}

pub(crate) fn panel_icons(stem: &str) -> (IconName, IconName) {
    let plain = in_weight("regular", stem).unwrap_or(FALLBACK);
    let filled = in_weight("fill", stem).unwrap_or(plain);
    (plain, filled)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_stem_gives_its_plain_and_its_selected_weight() {
        let cases = [
            ("git-branch", (IconName::GitBranch, IconName::GitBranchFill)),
            ("gear", (IconName::Gear, IconName::Gear)),
            ("no-such-icon", (FALLBACK, FALLBACK)),
        ];
        for (stem, expected) in cases {
            assert_eq!(panel_icons(stem), expected, "{stem}");
        }
    }
}
