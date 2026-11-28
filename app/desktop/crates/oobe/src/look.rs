use gpui::{Hsla, Rgba, rgb, rgba};
use ui::Appearance;

pub(crate) const HEADING_LINES: [&str; 2] = ["The IDE where agents", "do the heavy lifting."];
pub(crate) const WELCOME_LABEL: &str = "Get started with agents";
pub(crate) const CHECK_TITLE: &str = "System check";
pub(crate) const CHECK_CAPTION: &str = "Making sure everything's in place before you start.";
pub(crate) const GIT_BLOCKED: &str = "Git is required. Install it from git-scm.com.";
pub(crate) const SPACE_TITLE: &str = "Add your first space";
pub(crate) const SPACE_ABOUT: &str = "A space is the place where your repositories live. They don't have to be inside the space's folder \u{2014} but it's a natural home for them.";
pub(crate) const SPACE_MEMORY: &str = "Spaces are also where cross-repo plans, chats, and context get saved. Think of it as the shared memory for everything you're building.";
pub(crate) const ADD_SPACE_LABEL: &str = "Add a space";
pub(crate) const CHANGE_LABEL: &str = "Change";
pub(crate) const RETRY_LABEL: &str = "Check again";
pub(crate) const CONTINUE_LABEL: &str = "Continue";
pub(crate) const COLORS_TITLE: &str = "Pick its colors";
pub(crate) const COLORS_CAPTION: &str =
    "Each space keeps its own. Change them any time with the brush at the foot of the sidebar.";
pub(crate) const START_LABEL: &str = "Start building";

const LIGHT_FILL: u32 = 0xfafa_f8d1;
const DARK_FILL: u32 = 0x1414_13d6;
const LIGHT_INK: u32 = 0x0019_1917;
const DARK_INK: u32 = 0x00f4_f3ee;
const MOSS: u32 = 0x0060_6c38;
const DARK_MOSS_SHARE: f32 = 0.6;

pub(crate) fn fill(appearance: Appearance) -> Hsla {
    match appearance {
        Appearance::Light => rgba(LIGHT_FILL).into(),
        Appearance::Dark => rgba(DARK_FILL).into(),
    }
}

pub(crate) fn ink(appearance: Appearance) -> Hsla {
    match appearance {
        Appearance::Light => rgb(LIGHT_INK).into(),
        Appearance::Dark => rgb(DARK_INK).into(),
    }
}

pub(crate) fn mark_color(appearance: Appearance) -> Hsla {
    let moss = rgb(MOSS);
    if appearance == Appearance::Light {
        return moss.into();
    }
    let whitened = |channel: f32| channel * DARK_MOSS_SHARE + (1.0 - DARK_MOSS_SHARE);
    Rgba {
        r: whitened(moss.r),
        g: whitened(moss.g),
        b: whitened(moss.b),
        a: moss.a,
    }
    .into()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn is_close(
        color: Hsla,
        bytes: [f32; 4],
    ) -> bool {
        let color = Rgba::from(color);
        let channels = [color.r, color.g, color.b, color.a].into_iter();
        channels
            .zip(bytes)
            .all(|(channel, byte)| (channel * 255.0 - byte).abs() < 1.0)
    }

    #[test]
    fn each_appearance_has_its_fill_ink_and_mark() {
        type Case = (Appearance, [f32; 4], [f32; 4], [f32; 4]);
        const CASES: [Case; 2] = [
            (
                Appearance::Light,
                [250.0, 250.0, 248.0, 209.0],
                [25.0, 25.0, 23.0, 255.0],
                [96.0, 108.0, 56.0, 255.0],
            ),
            (
                Appearance::Dark,
                [20.0, 20.0, 19.0, 214.0],
                [244.0, 243.0, 238.0, 255.0],
                [159.6, 166.8, 135.6, 255.0],
            ),
        ];
        for (appearance, ground, text, mark) in CASES {
            assert!(is_close(fill(appearance), ground), "{appearance:?} fill");
            assert!(is_close(ink(appearance), text), "{appearance:?} ink");
            assert!(
                is_close(mark_color(appearance), mark),
                "{appearance:?} mark"
            );
        }
    }
}
