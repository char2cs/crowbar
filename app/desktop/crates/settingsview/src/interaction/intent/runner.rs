use gpui::{Context, Window};

use crate::interaction::intent::Intent;

pub(crate) trait Runner: Sized + 'static {
    fn run(
        &mut self,
        intent: Intent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    );
}
