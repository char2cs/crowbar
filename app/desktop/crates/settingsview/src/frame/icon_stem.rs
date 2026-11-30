use ui::IconName;

pub(crate) fn icon_named(stem: &str) -> Option<IconName> {
    in_weight("regular", stem)
}

pub(crate) fn rail_icon(stem: &str) -> Option<IconName> {
    in_weight("duotone", stem)
}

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

#[cfg(test)]
mod tests {
    use super::*;
    use settings::{Block, Page, default_schema};

    type Case = (&'static str, [Option<IconName>; 2]);

    #[test]
    fn finds_a_stem_in_its_weight_only() {
        const CASES: &[Case] = &[
            (
                "paint-brush",
                [
                    Some(IconName::PaintBrush),
                    Some(IconName::PaintBrushDuotone),
                ],
            ),
            ("robot", [None, Some(IconName::RobotDuotone)]),
            ("trash", [Some(IconName::Trash), None]),
            ("not-an-icon", [None, None]),
        ];
        for &(stem, found) in CASES {
            assert_eq!([icon_named(stem), rail_icon(stem)], found, "{stem}");
        }
    }

    #[test]
    fn every_icon_the_catalog_names_is_embedded_in_the_weight_it_is_drawn_in() {
        let schema = default_schema().unwrap();
        for page in schema.pages() {
            assert!(rail_icon(page.icon()).is_some(), "page {}", page.id());
        }
        let blocks = schema.pages().iter().flat_map(Page::blocks);
        for block in blocks {
            let stem = match block {
                Block::Empty(notice) => Some(notice.icon()),
                Block::Button(spec) => spec.icon_stem(),
                _ => None,
            };
            assert!(
                stem.is_none_or(|stem| icon_named(stem).is_some()),
                "{stem:?}"
            );
        }
    }
}
