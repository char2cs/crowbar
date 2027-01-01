use objc2::rc::Retained;
use objc2::runtime::{AnyClass, NSObjectProtocol as _, Sel};
use objc2::{MainThreadMarker, sel};
use objc2_ui_kit::{UIKeyboardType, UIView};

use crate::intent::keyboard::keyboard_kind::KeyboardKind;
use crate::ios::page::uikit_parent::windows;
use crate::macos::apple::{first_in_tree, on_next_turn, replace, untyped};

pub fn let_fields_choose_the_keyboard() {
    let Some(field) = field() else {
        return;
    };
    let names = (sel!(keyboardType), sel!(crowbarKeyboardType));
    let with: extern "C-unwind" fn(_, _) -> _ = keyboard_type;
    replace(field, names, untyped(with as *const ()));
}

#[must_use]
pub fn finds_text_field() -> bool {
    field().is_some()
}

pub fn choose_keyboard(kind: KeyboardKind) {
    let Some((main_thread, class)) = MainThreadMarker::new().zip(field()) else {
        return;
    };
    for window in windows(main_thread) {
        if let Some(view) = typed_into(window, class) {
            choose(view, kind);
        }
    }
}

fn choose(
    view: Retained<UIView>,
    kind: KeyboardKind,
) {
    let UIKeyboardType(asked) = type_of(kind);
    if view.tag() == asked {
        return;
    }
    view.setTag(asked);
    if view.isFirstResponder() {
        on_next_turn(move || view.reloadInputViews());
    }
}

fn typed_into(
    window: Retained<UIView>,
    class: &AnyClass,
) -> Option<Retained<UIView>> {
    first_in_tree(
        window,
        &|view: &Retained<UIView>| view.isKindOfClass(class),
        &|view: &Retained<UIView>| view.subviews().to_vec(),
    )
}

fn field() -> Option<&'static AnyClass> {
    AnyClass::get(c"GPUITextInputView")
        .filter(|class| class.instance_method(sel!(keyboardType)).is_some())
}

extern "C-unwind" fn keyboard_type(
    view: &UIView,
    _: Sel,
) -> UIKeyboardType {
    UIKeyboardType(view.tag())
}

fn type_of(kind: KeyboardKind) -> UIKeyboardType {
    match kind {
        KeyboardKind::Plain => UIKeyboardType::Default,
        KeyboardKind::Digits => UIKeyboardType::ASCIICapableNumberPad,
        KeyboardKind::Address => UIKeyboardType::URL,
    }
}

#[cfg(test)]
mod tests {
    use objc2::rc::Allocated;
    use objc2::runtime::ClassBuilder;
    use objc2::{ClassType as _, Message as _, msg_send};

    use super::*;
    use crate::ios::page::test_support::parentless;

    extern "C-unwind" fn always_plain(
        _: &UIView,
        _: Sel,
    ) -> UIKeyboardType {
        UIKeyboardType::Default
    }

    #[expect(
        unsafe_code,
        reason = "declares a class that is typed into as GPUI's is"
    )]
    fn typed() -> Retained<UIView> {
        let mut builder = ClassBuilder::new(c"GPUITextInputView", UIView::class()).unwrap();
        let method: extern "C-unwind" fn(_, _) -> _ = always_plain;
        // SAFETY: the function's signature is the selector's.
        unsafe { builder.add_method(sel!(keyboardType), method) };
        let class = builder.register();
        // SAFETY: the class just registered is a `UIView`.
        let view: Allocated<UIView> = unsafe { msg_send![class, alloc] };
        // SAFETY: `init` of an allocated view returns that view.
        unsafe { msg_send![view, init] }
    }

    #[test]
    #[expect(unsafe_code, reason = "asks the view just made as UIKit does")]
    fn the_field_that_is_typed_into_gets_the_keyboard_it_chose() {
        assert!(!finds_text_field(), "there is no such view yet");
        let (window, _) = parentless();
        window.view().addSubview(&typed());
        assert!(finds_text_field());
        let_fields_choose_the_keyboard();
        let found = typed_into(window.view().retain(), field().unwrap()).unwrap();
        for (kind, wanted) in [
            (KeyboardKind::Plain, UIKeyboardType::Default),
            (KeyboardKind::Digits, UIKeyboardType::ASCIICapableNumberPad),
            (KeyboardKind::Address, UIKeyboardType::URL),
            (KeyboardKind::Plain, UIKeyboardType::Default),
        ] {
            choose(found.clone(), kind);
            // SAFETY: the selector takes nothing and answers a keyboard type.
            let answered: UIKeyboardType = unsafe { msg_send![&found, keyboardType] };
            assert_eq!(answered, wanted, "{kind:?}");
        }
    }
}
