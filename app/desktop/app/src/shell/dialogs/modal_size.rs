use gpui::{Pixels, Size, px};

const SMALL: f32 = 440.0;
const MEDIUM: f32 = 720.0;
const LARGE: f32 = 960.0;
const WINDOW_ROOM: f32 = 48.0;
const LEAST_HEIGHT: f32 = 200.0;
const TOP: f32 = 180.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[cfg_attr(
    not(test),
    expect(
        dead_code,
        reason = "the modal runner that builds modals from manifest declarations lands next"
    )
)]
pub(crate) enum ModalSize {
    Small,
    Medium,
    Large,
    Full,
}

impl ModalSize {
    #[cfg_attr(
        not(test),
        expect(
            dead_code,
            reason = "the modal runner that builds modals from manifest declarations lands next"
        )
    )]
    pub(crate) fn from_decl(text: &str) -> Self {
        match text {
            "small" => Self::Small,
            "large" => Self::Large,
            "full" => Self::Full,
            _ => Self::Medium,
        }
    }

    pub(crate) fn extent(
        self,
        window: Size<Pixels>,
        wanted: Pixels,
    ) -> (Pixels, Pixels) {
        let width_room = (window.width - px(WINDOW_ROOM)).max(px(0.0));
        let height_room = (window.height - px(WINDOW_ROOM)).max(px(0.0));
        let width = match self {
            Self::Small => px(SMALL),
            Self::Medium => px(MEDIUM),
            Self::Large => px(LARGE),
            Self::Full => width_room,
        };
        let height = match self {
            Self::Full => height_room,
            _ => wanted.max(px(LEAST_HEIGHT)),
        };
        (width.min(width_room), height.min(height_room))
    }

    pub(crate) fn top(
        self,
        window: Pixels,
        height: Pixels,
    ) -> Pixels {
        let room = (window - height).max(px(0.0));
        match self {
            Self::Full => room / 2.0,
            _ => px(TOP).min(room),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::size;

    use super::*;

    type Case = (&'static str, ModalSize, (f32, f32), f32, (f32, f32, f32));

    const CASES: &[Case] = &[
        (
            "small",
            ModalSize::Small,
            (1280.0, 800.0),
            0.0,
            (440.0, 200.0, 180.0),
        ),
        (
            "medium grows",
            ModalSize::Medium,
            (1280.0, 800.0),
            400.0,
            (720.0, 400.0, 180.0),
        ),
        (
            "large",
            ModalSize::Large,
            (1280.0, 800.0),
            300.0,
            (960.0, 300.0, 180.0),
        ),
        (
            "clamped to the window",
            ModalSize::Large,
            (600.0, 500.0),
            900.0,
            (552.0, 452.0, 48.0),
        ),
        (
            "full",
            ModalSize::Full,
            (1280.0, 800.0),
            10.0,
            (1232.0, 752.0, 24.0),
        ),
        (
            "a window too short for the least height",
            ModalSize::Small,
            (500.0, 220.0),
            0.0,
            (440.0, 172.0, 48.0),
        ),
    ];

    #[test]
    fn a_modal_is_as_wide_as_its_size_and_as_tall_as_its_page_within_the_window() {
        for &(what, modal, (width, height), wanted, expected) in CASES {
            let window = size(px(width), px(height));
            let (card_width, card_height) = modal.extent(window, px(wanted));
            let top = modal.top(window.height, card_height);
            let got = (card_width.into(), card_height.into(), top.into());
            assert_eq!(got, expected, "{what}");
        }
    }

    #[test]
    fn a_manifest_size_names_one_of_the_four_and_anything_else_is_medium() {
        let cases = [
            ("small", ModalSize::Small),
            ("medium", ModalSize::Medium),
            ("large", ModalSize::Large),
            ("full", ModalSize::Full),
            ("", ModalSize::Medium),
        ];
        for (text, expected) in cases {
            assert_eq!(ModalSize::from_decl(text), expected, "{text}");
        }
    }
}
