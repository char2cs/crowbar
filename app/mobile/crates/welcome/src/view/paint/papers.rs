use backdrop::{Backdrop, conditions_of};
use gpui::{
    AnyElement, App, AppContext as _, Entity, IntoElement as _, ParentElement as _, Styled as _,
    div,
};
use gradient::SpaceTheme;
use ui::Theme;

const HALF_TURN: (f64, f64) = (0.0, 1.0);

#[derive(Debug)]
pub(crate) struct Papers {
    paper: Entity<Backdrop>,
    colors: Entity<Backdrop>,
}

impl Papers {
    pub(crate) fn blank(cx: &mut App) -> Self {
        Self {
            paper: cx.new(|_| Backdrop::default()),
            colors: cx.new(|_| Backdrop::default()),
        }
    }

    pub(crate) fn show(
        &self,
        theme: &Theme,
        space: SpaceTheme,
        cx: &mut App,
    ) {
        let conditions = conditions_of(theme);
        let mut grained = SpaceTheme::default();
        grained.texture_mut().turn_to(HALF_TURN.0, HALF_TURN.1);
        let looks = [(&self.paper, grained), (&self.colors, space)];
        for (sheet, look) in looks {
            sheet.update(cx, |sheet, cx| sheet.show(&look, conditions, cx));
        }
    }

    pub(crate) fn sheets(
        &self,
        (paper, colors): (f32, f32),
    ) -> Vec<AnyElement> {
        let sheets = [(&self.colors, colors), (&self.paper, paper)];
        let seen = sheets.into_iter().filter(|(_, share)| *share > 0.0);
        let drawn = seen.map(|(sheet, share)| {
            let whole = div().absolute().inset_0().opacity(share);
            whole.child(sheet.clone()).into_any_element()
        });
        drawn.collect()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn only_what_is_seen_is_drawn(cx: &mut TestAppContext) {
        type Shares = (f32, f32);
        const CASES: [(Shares, usize); 3] = [((1.0, 0.0), 1), ((0.5, 1.0), 2), ((0.0, 0.0), 0)];
        let papers = cx.update(Papers::blank);
        for (shares, wanted) in CASES {
            assert_eq!(papers.sheets(shares).len(), wanted, "{shares:?}");
        }
    }
}
