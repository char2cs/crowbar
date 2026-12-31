use gpui::{AnyView, App, Entity};
use sheet::{Face, Insets};
use stageview::{Levels, Standing};
use threadview::{Stand, View};

#[derive(Debug)]
pub(super) struct ThreadsBody(pub(super) Entity<View>);

impl Levels for ThreadsBody {
    fn stand(
        &self,
        standing: Standing,
        cx: &mut App,
    ) -> AnyView {
        self.0
            .update(cx, |threads, cx| threads.stand(stand(standing), cx));
        self.0.clone().into()
    }

    fn leading(
        &self,
        level: u16,
        cx: &App,
    ) -> Face {
        self.0.read(cx).leading(level)
    }

    fn press(
        &self,
        id: &str,
        cx: &mut App,
    ) {
        self.0.update(cx, |threads, cx| threads.press(id, cx));
    }
}

fn stand(standing: Standing) -> Stand {
    let insets = Insets {
        top: standing.top.into(),
        left: 0.0,
        bottom: standing.bottom.into(),
        right: 0.0,
    };
    Stand {
        level: standing.level,
        levels: standing.levels,
        x: standing.x,
        read: standing.share_of_the_thread,
        insets,
        leading: standing.leading,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn the_list_moves_with_its_page_in_the_same_frame(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let row = opened.part("row inv demo").left();
        opened.open_the_hosts();
        let page = opened.left_of("page-threads");
        assert!(page > px(0.0));
        assert_eq!(opened.part("row inv demo").left(), row + page);
    }
}
