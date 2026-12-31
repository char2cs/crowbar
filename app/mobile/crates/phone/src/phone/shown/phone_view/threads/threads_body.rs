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
        left: standing.sides.left,
        bottom: standing.bottom.into(),
        right: standing.sides.right,
    };
    Stand {
        level: standing.level,
        levels: standing.levels,
        x: standing.x,
        read: standing.share_of_the_thread,
        insets,
        leading: standing.leading,
        words: standing.words,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::Frame;
    use stage::Sides;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[test]
    fn the_list_hears_how_much_of_its_words_is_seen() {
        let (left, right) = (59.0, 84.0);
        let standing = Standing {
            level: 1,
            levels: Vec::new(),
            x: 0.0,
            share_of_the_thread: 0.75,
            leading: Frame::square((12.0, 6.0), 44.0),
            words: 0.25,
            top: px(62.0),
            bottom: px(34.0),
            sides: Sides { left, right },
        };
        let heard = stand(standing);
        assert_eq!((heard.level, heard.read, heard.words), (1, 0.75, 0.25));
        assert_eq!((heard.insets.left, heard.insets.right), (59.0, 84.0));
        assert_eq!((heard.insets.top, heard.insets.bottom), (62.0, 34.0));
    }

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
