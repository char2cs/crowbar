use platform::KeyboardKind;
use sheet::Request;
use ui::Appearance;

pub trait Voice {
    fn say(
        &self,
        request: &Request,
    );

    fn put_the_bar_on(
        &self,
        ground: Appearance,
    );

    fn choose_keyboard(
        &self,
        kind: KeyboardKind,
    );
}
