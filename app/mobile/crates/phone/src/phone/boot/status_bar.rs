use gpui_ios::StatusBarContentStyle;
use ui::Appearance;

pub(super) fn stand_on(ground: Appearance) {
    gpui_ios::ios::set_status_bar_style(content_on(ground));
}

fn content_on(ground: Appearance) -> StatusBarContentStyle {
    match ground {
        Appearance::Light => StatusBarContentStyle::Dark,
        Appearance::Dark => StatusBarContentStyle::Light,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_clock_is_light_on_what_is_dark() {
        assert_eq!(content_on(Appearance::Dark), StatusBarContentStyle::Light);
        assert_eq!(content_on(Appearance::Light), StatusBarContentStyle::Dark);
    }
}
