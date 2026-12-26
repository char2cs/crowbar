#[cfg(test)]
mod tests {
    use gpui::Hsla;
    use gradient::{Backing, Conditions, Rgb, Scheme};
    use ui::{Surface, Theme, Vibrancy};

    use super::super::tinting::tint_of;
    use gpui::Rgba;
    use gradient::{SpaceTheme, Tint};

    fn rgb_of_hsla(color: Hsla) -> Rgb {
        let color = Rgba::from(color);
        let byte = |channel: f32| {
            let wanted = channel * 255.0;
            (0..=u8::MAX)
                .find(|&step| f32::from(step) + 0.5 > wanted)
                .unwrap_or(u8::MAX)
        };
        Rgb::from([color.r, color.g, color.b].map(byte))
    }

    type Token = fn(&ui::Palette) -> Hsla;

    const SIGNALS: [Token; 3] = [
        ui::Palette::pane_accent,
        ui::Palette::destructive,
        ui::Palette::warning,
    ];

    fn assert_signals_stand_out(
        preset: &gradient::Preset,
        scheme: Scheme,
    ) {
        let conditions = Conditions::new(scheme, Backing::Opaque);
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset);
        theme.set_opacity(0.8);
        let space = Tint::of(&theme, conditions);
        let chrome = Theme::default().with_tint(tint_of(&space));
        let chrome = chrome.palette(Surface::Chrome);
        for read in SIGNALS {
            let color = rgb_of_hsla(read(&chrome));
            let ratio = gradient::contrast_ratio(color, space.solid());
            assert!(ratio >= 2.9, "{preset:?} {color:?}: {ratio}");
        }
    }

    #[test]
    fn every_signal_on_the_chrome_can_be_told_from_a_themed_window() {
        for preset in gradient::pages().iter().flatten() {
            assert_signals_stand_out(preset, Scheme::Dark);
            assert_signals_stand_out(preset, Scheme::Light);
        }
    }

    const FOUR: [Conditions; 4] = [
        Conditions::new(Scheme::Light, Backing::Translucent),
        Conditions::new(Scheme::Dark, Backing::Translucent),
        Conditions::new(Scheme::Light, Backing::Opaque),
        Conditions::new(Scheme::Dark, Backing::Opaque),
    ];

    fn installed(conditions: Conditions) -> Theme {
        let mode = match conditions.scheme() {
            Scheme::Light => ui::ThemeMode::Light,
            Scheme::Dark => ui::ThemeMode::Dark,
        };
        let vibrancy = match conditions.backing() {
            Backing::Opaque => Vibrancy::None,
            Backing::Translucent => Vibrancy::Translucent,
        };
        Theme::default().with_mode(mode).with_vibrancy(vibrancy)
    }

    fn over(
        top: Hsla,
        ground: Rgb,
    ) -> Rgb {
        let top = Rgba::from(top);
        let under = ground.channels().map(|channel| f32::from(channel) / 255.0);
        let [r, g, b] = [(top.r, under[0]), (top.g, under[1]), (top.b, under[2])]
            .map(|(over, under)| over * top.a + under * (1.0 - top.a));
        rgb_of_hsla(Hsla::from(Rgba { r, g, b, a: 1.0 }))
    }

    fn ratio(
        text: Hsla,
        ground: Rgb,
    ) -> f64 {
        gradient::contrast_ratio(over(text, ground), ground)
    }

    fn assert_text_reads(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) {
        let space = Tint::of(theme, conditions);
        let themed = installed(conditions).with_tint(tint_of(&space));
        let chrome = themed.palette(Surface::Chrome);
        let window = themed.palette(Surface::Window);
        let ground = space.solid();
        let field = over(chrome.sidebar_element_hover(), ground);
        let selected = over(chrome.sidebar_selected(), ground);
        let pane = over(window.pane_chrome_bg(), ground);
        let found = [
            ("text", ratio(chrome.foreground(), ground), 4.5),
            ("placeholder", ratio(chrome.muted_foreground(), field), 3.7),
            (
                "selected",
                ratio(chrome.sidebar_selected_foreground(), selected),
                4.5,
            ),
            ("pane", ratio(window.foreground(), pane), 4.5),
            ("pane muted", ratio(window.muted_foreground(), pane), 3.0),
        ];
        let low = found.iter().find(|&&(_, ratio, floor)| ratio < floor);
        assert_eq!(low, None, "{theme:?} {conditions:?}: {found:?}");
    }

    #[test]
    fn every_surface_s_text_reads_over_a_single_colour_theme() {
        let presets = gradient::pages().iter().flatten();
        let single = presets.filter(|preset| preset.swatch().len() == 1);
        let themes = single.flat_map(|preset| [0.30, 0.55, 0.8].map(|at| worn(preset, at)));
        let cases = themes.flat_map(|theme| FOUR.map(|conditions| (theme.clone(), conditions)));
        for (theme, conditions) in cases {
            assert_text_reads(&theme, conditions);
        }
    }

    fn assert_hover_is_subtle(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) {
        let space = Tint::of(theme, conditions);
        let themed = installed(conditions).with_tint(tint_of(&space));
        let chrome = themed.palette(Surface::Chrome);
        let ground = space.solid();
        let hovered = over(chrome.sidebar_tab_hover(), ground);
        let pairs = ground.channels().into_iter().zip(hovered.channels());
        let step = pairs.map(|(a, b)| a.abs_diff(b)).max();
        assert!(
            step <= Some(32),
            "{theme:?} {conditions:?}: {ground:?} {hovered:?}"
        );
        let label = gradient::contrast_ratio(over(chrome.foreground(), hovered), hovered);
        assert!(label >= 3.0, "{theme:?} {conditions:?}: {label}");
    }

    #[test]
    fn a_hovered_tab_only_lifts_its_ground_a_little_and_still_reads() {
        let presets = gradient::pages().iter().flatten();
        let themes = presets.flat_map(|preset| [0.30, 0.55, 0.8].map(|at| worn(preset, at)));
        let cases = themes.flat_map(|theme| FOUR.map(|conditions| (theme.clone(), conditions)));
        for (theme, conditions) in cases {
            assert_hover_is_subtle(&theme, conditions);
        }
    }

    fn worn(
        preset: &gradient::Preset,
        opacity: f64,
    ) -> SpaceTheme {
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset);
        theme.set_opacity(opacity);
        theme
    }
}
