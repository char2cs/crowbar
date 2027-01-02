use backdrop::{Backdrop, conditions_of};
use gpui::{
    AnyElement, App, AppContext as _, Entity, IntoElement as _, ParentElement as _, Styled as _,
    div,
};
use gradient::SpaceTheme;
use ui::{Surface, Theme};

#[derive(Debug)]
pub(crate) struct Ground {
    colors: Entity<Backdrop>,
}

impl Ground {
    pub(crate) fn blank(cx: &mut App) -> Self {
        Self {
            colors: cx.new(|_| Backdrop::default()),
        }
    }

    pub(crate) fn show(
        &self,
        theme: &Theme,
        space: &SpaceTheme,
        cx: &mut App,
    ) {
        let conditions = conditions_of(theme);
        self.colors
            .update(cx, |colors, cx| colors.show(space, conditions, cx));
    }

    pub(crate) fn sheets(
        &self,
        theme: &Theme,
        (plain, colors): (f32, f32),
    ) -> Vec<AnyElement> {
        let page = theme.palette(Surface::Window).pane_background();
        let whole = |share: f32| div().absolute().inset_0().opacity(share);
        let sheets = [
            (colors, whole(colors).child(self.colors.clone())),
            (plain, whole(plain).bg(page)),
        ];
        let seen = sheets.into_iter().filter(|(share, _)| *share > 0.0);
        seen.map(|(_, sheet)| sheet.into_any_element()).collect()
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
        let ground = cx.update(Ground::blank);
        for (shares, wanted) in CASES {
            let sheets = ground.sheets(&Theme::default(), shares);
            assert_eq!(sheets.len(), wanted, "{shares:?}");
        }
    }
}
