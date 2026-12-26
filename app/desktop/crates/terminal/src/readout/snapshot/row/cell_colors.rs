use alacritty_terminal::term::cell::{Cell, Flags};

use crate::readout::snapshot::palette::ColorSource;
use crate::readout::snapshot::palette::Rgb;

const XTERM_CLEAR_AS_INK: Rgb = Rgb::from_hex(0);

pub(crate) fn cell_colors(
    colors: &ColorSource<'_>,
    cell: &Cell,
) -> (Rgb, Rgb) {
    let flags = cell.flags;
    let mut foreground = colors.resolve(cell.fg, flags);
    let mut background = colors.resolve(cell.bg, Flags::empty());
    if flags.contains(Flags::INVERSE) {
        std::mem::swap(&mut foreground, &mut background);
        foreground = inverse_ink(colors, foreground);
    }
    if flags.contains(Flags::DIM) {
        foreground = foreground.dimmed();
    }
    if flags.contains(Flags::HIDDEN) {
        foreground = background;
    }
    (foreground, background)
}

fn inverse_ink(
    colors: &ColorSource<'_>,
    ink: Rgb,
) -> Rgb {
    let background = colors.palette.background;
    let black_reads_as_clear = ink == background && !background.is_light();
    if black_reads_as_clear {
        return XTERM_CLEAR_AS_INK;
    }
    ink
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::readout::snapshot::Palette;

    const INVERSE_CASES: [(u32, u32, u32); 2] = [
        (0xf2_f0ea, 0x1c_1c1a, 0x00_0000),
        (0x1c_1c1a, 0xfb_faf7, 0xfb_faf7),
    ];

    fn inverse_cell_colors(
        foreground: u32,
        background: u32,
    ) -> (Rgb, Rgb) {
        let palette = Palette {
            foreground: Rgb::from_hex(foreground),
            background: Rgb::from_hex(background),
            cursor: Rgb::from_hex(3),
            ansi: [Rgb::from_hex(4); 16],
        };
        let colors = ColorSource {
            palette: &palette,
            overrides: &alacritty_terminal::term::color::Colors::default(),
        };
        let cell = Cell {
            flags: Flags::INVERSE,
            ..Cell::default()
        };
        cell_colors(&colors, &cell)
    }

    #[test]
    fn inverse_text_is_black_as_xterm_draws_it_on_dark_and_stays_readable_on_light() {
        for (foreground, background, ink) in INVERSE_CASES {
            let expected = (Rgb::from_hex(ink), Rgb::from_hex(foreground));
            let drawn = inverse_cell_colors(foreground, background);
            assert_eq!(drawn, expected, "background {background:06x}");
        }
    }
}
