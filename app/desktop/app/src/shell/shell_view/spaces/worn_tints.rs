use gradient::{Conditions, SpaceTheme};
use ui::SpaceTint;

const HELD: usize = 2;

type Look = (SpaceTheme, Conditions);

#[derive(Default)]
pub(crate) struct WornTints {
    held: Vec<(Look, SpaceTint)>,
}

impl WornTints {
    pub(crate) fn of(
        &mut self,
        (theme, conditions): (&SpaceTheme, Conditions),
        solve: impl FnOnce() -> SpaceTint,
    ) -> SpaceTint {
        let kept = self.held.iter();
        let found = kept
            .filter(|((held, under), _)| held == theme && *under == conditions)
            .map(|(_, worn)| *worn)
            .next();
        if let Some(worn) = found {
            return worn;
        }
        let worn = solve();
        self.held.insert(0, ((theme.clone(), conditions), worn));
        self.held.truncate(HELD);
        worn
    }
}

#[cfg(test)]
mod tests {
    use gradient::{Backing, Scheme};
    use ui::Appearance;

    use super::*;

    const LIGHT: Conditions = Conditions::new(Scheme::Light, Backing::Opaque);
    const DARK: Conditions = Conditions::new(Scheme::Dark, Backing::Opaque);

    fn solved(
        tints: &mut WornTints,
        look: (&SpaceTheme, Conditions),
    ) -> u32 {
        let mut solves = 0;
        tints.of(look, || {
            solves += 1;
            SpaceTint::of(gpui::rgb(0x0011_2233), Appearance::Dark)
        });
        solves
    }

    #[test]
    fn the_two_ends_of_a_slide_are_each_solved_once_however_long_it_runs() {
        let mut textured = SpaceTheme::default();
        textured.set_opacity(0.8);
        let plain = SpaceTheme::default();
        let mut tints = WornTints::default();
        let frame = [(&plain, DARK), (&textured, DARK)];
        let first: u32 = frame.iter().map(|look| solved(&mut tints, *look)).sum();
        let later: u32 = frame
            .iter()
            .cycle()
            .take(20)
            .map(|look| solved(&mut tints, *look))
            .sum();
        assert_eq!((first, later), (2, 0));
        assert_eq!(solved(&mut tints, (&plain, LIGHT)), 1, "other conditions");
    }
}
