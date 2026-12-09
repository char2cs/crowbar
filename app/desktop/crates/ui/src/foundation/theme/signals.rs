use gpui::{Hsla, Rgba};

use crate::foundation::theme::appearance::Appearance;
use crate::foundation::theme::palette::Palette;
use crate::foundation::theme::palette::color_mix::mix;

const WHOLE: f32 = 255.0;
const SIGNAL_COUNT: usize = 12;

macro_rules! signals {
    ($count:ident; $($field:ident),* $(,)?) => {
        #[derive(Debug, Clone, Copy, PartialEq, Eq)]
        pub(crate) struct Signals([u8; $count]);

        impl Signals {
            pub(crate) fn of(
                palette: &Palette,
                share: impl Fn(Rgba) -> f32,
            ) -> Self {
                Self([$(in_255ths(share(palette.$field))),*])
            }

            pub(crate) fn on(
                self,
                palette: Palette,
                appearance: Appearance,
            ) -> Palette {
                let Self(shares) = self;
                let mut shares = shares.into_iter();
                let mut moved = |color| {
                    shifted(color, shares.next().unwrap_or(0), appearance)
                };
                Palette {
                    $($field: moved(palette.$field),)*
                    ..palette
                }
            }
        }
    };
}

signals!(
    SIGNAL_COUNT;
    destructive,
    success,
    warning,
    info,
    sidebar_count_added,
    sidebar_count_deleted,
    git_added,
    git_deleted,
    git_modified,
    git_modified_staged,
    git_untracked,
    git_renamed,
);

pub(crate) fn in_255ths(share: f32) -> u8 {
    let wanted = share.clamp(0.0, 1.0) * WHOLE;
    (0..=u8::MAX)
        .find(|&step| f32::from(step) + 0.5 > wanted)
        .unwrap_or(u8::MAX)
}

pub(crate) fn shifted(
    color: Rgba,
    share: u8,
    appearance: Appearance,
) -> Rgba {
    let shade = match appearance {
        Appearance::Light => 0.0,
        Appearance::Dark => 1.0,
    };
    let end = Rgba {
        r: shade,
        g: shade,
        b: shade,
        a: color.a,
    };
    let moved = f32::from(share) / WHOLE;
    Rgba::from(mix(Hsla::from(color), Hsla::from(end), moved))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_signals_move_toward_the_chrome_s_end() {
        const CASES: &[(Appearance, f32)] = &[(Appearance::Light, 0.0), (Appearance::Dark, 1.0)];
        for &(appearance, end) in CASES {
            let base = Palette::base(appearance);
            let moved = Signals::of(&base, |_| 1.0).on(base, appearance);
            assert_eq!(moved.foreground, base.foreground);
            assert!((moved.git_added.r - end).abs() < 0.01, "{appearance:?}");
            let kept = Signals::of(&base, |_| 0.0).on(base, appearance);
            assert!((kept.git_added.r - base.git_added.r).abs() < 0.01);
        }
    }
}
