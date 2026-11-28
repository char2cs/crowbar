use gpui::{Hsla, Rgba};

use crate::foundation::theme::appearance::Appearance;
use crate::foundation::theme::color_mix::mix;

pub(crate) mod color;
mod dark;
mod light;

macro_rules! palette {
    ($($field:ident => $css:literal),* $(,)?) => {
        #[derive(Debug, Clone, Copy, PartialEq)]
        pub struct Palette {
            $(pub(super) $field: Rgba,)*
        }

        impl Palette {
            pub(super) fn toward(
                self,
                to: Self,
                progress: f32,
            ) -> Self {
                Self {
                    $($field: between(self.$field, to.$field, progress),)*
                }
            }

            $(
                #[doc = concat!("The `", $css, "` token.")]
                pub fn $field(&self) -> Hsla {
                    Hsla::from(self.$field)
                }
            )*
        }
    };
}

fn between(
    from: Rgba,
    to: Rgba,
    progress: f32,
) -> Rgba {
    if from == to || progress >= 1.0 {
        return to;
    }
    Rgba::from(mix(Hsla::from(from), Hsla::from(to), progress))
}

palette! {
    background => "--background",
    pane_background => "--pane-background",
    pane_chrome_bg => "--pane-chrome-bg",
    chrome_bg => "--chrome-bg",
    foreground => "--foreground",
    card => "--card",
    popover => "--popover",
    muted => "--muted",
    muted_foreground => "--muted-foreground",
    accent => "--accent",
    accent_foreground => "--accent-foreground",
    border => "--border",
    input => "--input",
    ring => "--ring",
    primary => "--primary",
    primary_foreground => "--primary-foreground",
    secondary => "--secondary",
    secondary_foreground => "--secondary-foreground",
    destructive => "--destructive",
    destructive_foreground => "--destructive-foreground",
    success => "--success",
    success_foreground => "--success-foreground",
    warning => "--warning",
    warning_foreground => "--warning-foreground",
    info => "--info",
    info_foreground => "--info-foreground",
    control_surface => "--control-surface",
    control_foreground => "--control-foreground",
    control_muted_foreground => "--control-muted-foreground",
    control_highlight => "--control-highlight",
    elevated_highlight => "--elevated-highlight",
    pane_accent => "--pane-accent",
    editor_selection => "--editor-selection",
    sidebar => "--sidebar",
    sidebar_foreground => "--sidebar-foreground",
    sidebar_border => "--sidebar-border",
    sidebar_accent => "--sidebar-accent",
    sidebar_element_idle => "--sidebar-element-idle",
    sidebar_element_hover => "--sidebar-element-hover",
    sidebar_element_press => "--sidebar-element-press",
    sidebar_tab_hover => "--sidebar-tab-hover",
    sidebar_selected => "--sidebar-selected",
    sidebar_selected_foreground => "--sidebar-selected-foreground",
    sidebar_selected_border => "--sidebar-selected-border",
    sidebar_selected_shadow => "--sidebar-selected-shadow",
    sidebar_solid => "--sidebar-solid",
    sidebar_count_added => "--sidebar-count-added",
    sidebar_count_deleted => "--sidebar-count-deleted",
    sidebar_drop_line => "--sidebar-drop-line",
    sidebar_drop_nest => "--sidebar-drop-nest",
    sidebar_drop_nest_edge => "--sidebar-drop-nest-edge",
    git_added => "--git-added",
    git_deleted => "--git-deleted",
    git_modified => "--git-modified",
    git_modified_staged => "--git-modified-staged",
    git_untracked => "--git-untracked",
    git_renamed => "--git-renamed",
    syntax_comment => "--syntax-comment",
    syntax_punctuation => "--syntax-punctuation",
    syntax_operator => "--syntax-operator",
    syntax_keyword => "--syntax-keyword",
    syntax_string => "--syntax-string",
    syntax_number => "--syntax-number",
    syntax_constant => "--syntax-constant",
    syntax_function => "--syntax-function",
    syntax_type => "--syntax-type",
    syntax_property => "--syntax-property",
    syntax_tag => "--syntax-tag",
    syntax_attribute => "--syntax-attribute",
    syntax_boolean => "--syntax-boolean",
    syntax_regex => "--syntax-regex",
    syntax_variable => "--syntax-variable",
}

impl Palette {
    /// These colours drawn over `ground`, the fill a cut-out paints to hide what is under it.
    #[must_use]
    pub fn on_ground(
        self,
        ground: Hsla,
    ) -> Self {
        Self {
            chrome_bg: ground.into(),
            ..self
        }
    }

    pub(crate) fn base(appearance: Appearance) -> Self {
        match appearance {
            Appearance::Light => light::PALETTE,
            Appearance::Dark => dark::PALETTE,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_ground_replaces_only_what_the_chrome_stands_on() {
        let cases = [Appearance::Light, Appearance::Dark];
        for appearance in cases {
            let base = Palette::base(appearance);
            let ground = base.sidebar_solid();
            let grounded = base.on_ground(ground);
            let read = Hsla::from(Rgba::from(ground));
            assert_eq!(grounded.chrome_bg(), read, "{appearance:?}");
            assert_eq!(grounded.background(), base.background(), "{appearance:?}");
        }
    }

    #[test]
    fn light_and_dark_palettes_differ() {
        assert_ne!(
            Palette::base(Appearance::Light).background(),
            Palette::base(Appearance::Dark).background()
        );
    }

    #[test]
    fn text_is_darker_than_the_page_in_light_mode() {
        let palette = Palette::base(Appearance::Light);
        assert!(palette.foreground().l < palette.background().l);
    }
}
