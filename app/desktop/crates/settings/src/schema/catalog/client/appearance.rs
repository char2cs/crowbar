use crate::schema::Control;
use crate::schema::ControlWidth;
use crate::schema::Page;
use crate::schema::Section;
use crate::schema::catalog::number_setting::NumberSetting;
use crate::schema::catalog::rows::row;

const PLACE_ON_TOUCH: u8 = 3;

const UI_FONT_SIZE: NumberSetting = NumberSetting::normalized((10.0, 24.0, 0.5), 15.0);

pub(super) fn page() -> Page {
    Page::new("appearance", "Appearance", "paint-brush")
        .on_touch((PLACE_ON_TOUCH, "Fonts & display"))
        .indexed(crate::schema::catalog::search_index::entries(
            crate::schema::catalog::search_index::APPEARANCE,
        ))
        .block(icons())
        .block(typography())
}

fn icons() -> Section {
    Section::new("Icons").row(row(
        ("iconTheme", "Icon Theme"),
        "Icons displayed in the file tree and tabs",
        Control::select(
            &[
                ("classic", "Classic"),
                ("material", "Material Icons"),
                ("colorful-material", "Colorful Material Icons"),
                ("compact", "Compact"),
                ("minimal", "Minimal Icons"),
                ("none", "None"),
            ],
            ControlWidth::Wide,
        ),
        "material",
    ))
}

fn typography() -> Section {
    Section::new("Typography")
        .row(row(
            ("uiFontFamily", "UI Font Family"),
            "Font family for UI elements (file tree, markdown, etc.)",
            Control::provided_select("fonts", ControlWidth::Text),
            "CalSansUI",
        ))
        .row(row(
            ("headingFontFamily", "Heading Font Family"),
            "Font for headings — Markdown titles, dialog titles, settings section titles",
            Control::provided_select("fonts", ControlWidth::Text),
            "Instrument Serif",
        ))
        .row(row(
            ("uiFontSize", "UI Font Size"),
            "Adjust UI text and icon scale in 0.5px steps",
            UI_FONT_SIZE.snapped(ControlWidth::Compact),
            UI_FONT_SIZE.default,
        ))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rows_follow_the_spec_order_and_every_section_shows_its_header() {
        let page = page();
        let keys: Vec<&str> = page.rows().map(|row| row.key().as_str()).collect();
        assert_eq!(
            keys,
            [
                "iconTheme",
                "uiFontFamily",
                "headingFontFamily",
                "uiFontSize",
            ]
        );
        let headers: Vec<bool> = page
            .blocks
            .iter()
            .filter_map(|block| match block {
                crate::schema::Block::Section(section) => Some(section.show_header),
                _ => None,
            })
            .collect();
        assert_eq!(headers, [true, true]);
    }

    #[test]
    fn icon_themes_are_offered_in_registration_order() {
        let page = page();
        let Some(icon) = page.rows().find(|row| row.key().as_str() == "iconTheme") else {
            panic!("no icon theme row");
        };
        let Control::Select {
            source: crate::schema::ChoiceSource::Fixed(choices),
            ..
        } = icon.control()
        else {
            panic!("icon theme is not a fixed select");
        };
        let labels: Vec<&str> = choices.iter().map(crate::values::Choice::label).collect();
        assert_eq!(
            labels,
            [
                "Classic",
                "Material Icons",
                "Colorful Material Icons",
                "Compact",
                "Minimal Icons",
                "None"
            ]
        );
    }
}
