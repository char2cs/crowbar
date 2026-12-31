use gpui::Pixels;
use gradient::{
    Backing, ColorDot, ColorStep, PageTurn, Preset, Rgb, Texture, TextureKind, ThemeEdit, pages,
};
use sheet::{Amount, Choice, Color, Dot, Point, Scheme, Theme, ThemeStep};

use crate::phone::panel::theme::picker::Picker;
use crate::phone::panel::theme::texture_name::named;

const BYTE: f32 = 255.0;
const KNOB_STEP: f32 = 1.0;

pub(super) fn theme(
    picker: &Picker,
    (title, scheme): (&str, Scheme),
) -> Theme {
    let edit = &picker.edit;
    let texture = edit.theme().texture();
    let dots = edit.theme().field().dots();
    let swatches = pages().get(picker.page).into_iter().flatten();
    Theme {
        title: title.to_owned(),
        dots: dots.iter().map(dot).collect(),
        strength: strength(edit),
        textures: TextureKind::ALL.map(choice).into(),
        texture: Some(named(texture.kind()).to_owned()),
        depth: depth(texture),
        scheme,
        swatches: swatches.filter_map(swatch).collect(),
        steps: steps(picker, dots.len()),
    }
}

fn strength(edit: &ThemeEdit) -> Amount {
    let backing = edit.backing();
    Amount {
        value: narrow(edit.strength()),
        least: narrow(backing.opacity_floor()),
        most: narrow(backing.opacity_ceiling()),
        step: narrow(Backing::OPACITY_STEP),
    }
}

fn depth(texture: Texture) -> Amount {
    Amount {
        value: f32::from(texture.step()),
        least: 0.0,
        most: f32::from(Texture::LAST_STEP),
        step: KNOB_STEP,
    }
}

fn narrow(value: f64) -> f32 {
    f32::from(Pixels::from(value))
}

fn dot(dot: &ColorDot) -> Dot {
    let [x, y] = dot.at().share().map(narrow);
    Dot {
        at: Point { x, y },
        color: color(dot.color()),
    }
}

fn color(color: Rgb) -> Color {
    let [red, green, blue] = color.channels().map(|channel| f32::from(channel) / BYTE);
    Color {
        red,
        green,
        blue,
        alpha: 1.0,
    }
}

fn swatch(preset: &Preset) -> Option<Color> {
    preset.swatch().first().copied().map(color)
}

fn choice(kind: TextureKind) -> Choice {
    let name = named(kind).to_owned();
    Choice {
        id: name.clone(),
        title: name,
        detail: None,
        icon: None,
    }
}

fn steps(
    picker: &Picker,
    dots: usize,
) -> Vec<ThemeStep> {
    let colors = [
        (
            ThemeStep::AddDot,
            ColorStep::Add.is_possible(dots) || dots == 0,
        ),
        (ThemeStep::RemoveDot, ColorStep::Remove.is_possible(dots)),
        (ThemeStep::NextHarmony, ColorStep::Harmony.is_possible(dots)),
    ];
    let turns = [
        (ThemeStep::PreviousSwatches, PageTurn::Back),
        (ThemeStep::NextSwatches, PageTurn::Forward),
    ];
    let turns = turns.map(|(step, turn)| (step, turn.is_possible(picker.page)));
    let all = colors.into_iter().chain(turns);
    all.filter(|(_, is_possible)| *is_possible)
        .map(|(step, _)| step)
        .collect()
}

#[cfg(test)]
mod tests {
    use gradient::SpaceTheme;

    use super::*;

    type Case = (usize, usize, &'static [ThemeStep]);

    #[test]
    fn a_step_is_offered_while_it_leads_somewhere() {
        use ThemeStep::{AddDot, NextHarmony, NextSwatches, PreviousSwatches, RemoveDot};
        let cases: [Case; 4] = [
            (0, 0, &[AddDot, NextSwatches]),
            (1, 0, &[AddDot, RemoveDot, NextSwatches]),
            (
                2,
                1,
                &[
                    AddDot,
                    RemoveDot,
                    NextHarmony,
                    PreviousSwatches,
                    NextSwatches,
                ],
            ),
            (3, usize::MAX, &[RemoveDot, NextHarmony, PreviousSwatches]),
        ];
        for (dots, page, want) in cases {
            let mut picker = Picker::new(SpaceTheme::default(), Backing::Opaque);
            picker.page = page.min(gradient::last_page());
            assert_eq!(steps(&picker, dots), want, "{dots} dots on page {page}");
        }
    }

    #[test]
    fn every_swatch_has_its_color() {
        for page in pages() {
            assert_eq!(page.iter().filter_map(swatch).count(), page.len());
        }
    }
}
