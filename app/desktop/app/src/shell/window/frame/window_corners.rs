pub(crate) fn draw_continuous() {
    #[cfg(target_os = "macos")]
    platform::draw_continuous_corners();
}

#[cfg(all(test, target_os = "macos"))]
mod tests {
    use std::sync::Arc;

    use gpui::{
        AppContext as _, Context, HeadlessAppContext, IntoElement, NoopTextSystem,
        ParentElement as _, Pixels, Render, Styled as _, Window, div, px, rgb, size,
    };

    const SIDE: Pixels = px(400.0);
    const RADIUS: Pixels = px(100.0);
    const CIRCLE_ONLY: (u32, u32) = (201, 1);
    const CENTRE: (u32, u32) = (400, 400);

    struct Card(Pixels);

    impl Render for Card {
        fn render(
            &mut self,
            _window: &mut Window,
            _cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let card = div().size_full().rounded(self.0).bg(rgb(0x00ff_0000));
            div().size_full().bg(rgb(0x0000_00ff)).child(card)
        }
    }

    #[test]
    fn a_rounded_card_is_drawn_with_a_continuous_corner() {
        super::draw_continuous();
        let text = Arc::new(NoopTextSystem::new());
        let mut cx = HeadlessAppContext::with_platform(text, Arc::new(()), || {
            gpui_platform::current_headless_renderer()
        });
        let window = cx
            .open_window(size(SIDE, SIDE), |_, cx| cx.new(|_| Card(RADIUS)))
            .unwrap();
        cx.run_until_parked();
        let drawn = cx.capture_screenshot(window.into()).unwrap();

        assert_eq!(drawn.width(), 800, "two pixels a point");
        let red = |(x, y): (u32, u32)| drawn.get_pixel(x, y)[0];
        assert!(red(CENTRE) > 200, "the card is drawn");
        assert!(
            red(CIRCLE_ONLY) < 100,
            "its corner is continuous, not round"
        );
    }
}
