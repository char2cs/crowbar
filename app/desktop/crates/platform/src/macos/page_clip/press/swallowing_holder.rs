use objc2::rc::Retained;
use objc2::runtime::{AnyClass, ClassBuilder, Sel};
use objc2::{ClassType as _, MainThreadMarker, Message as _, msg_send, sel};
use objc2_app_kit::NSView;

#[derive(Debug)]
pub struct SwallowingHolder {
    view: Retained<NSView>,
    _next: Retained<NSView>,
}

impl SwallowingHolder {
    #[expect(unsafe_code, reason = "makes and links a view of the declared class")]
    pub fn within(
        content: &NSView,
        next: &NSView,
        _main_thread: MainThreadMarker,
    ) -> Option<Self> {
        // SAFETY: `new` returns an instance of the NSView subclass just registered.
        let view: Retained<NSView> = unsafe { msg_send![class()?, new] };
        content.addSubview(&view);
        // SAFETY: the holder keeps `next` alive and clears the link when dropped.
        unsafe { view.setNextResponder(Some(next)) };
        Some(Self {
            view,
            _next: next.retain(),
        })
    }

    pub fn view(&self) -> &NSView {
        &self.view
    }

    #[expect(unsafe_code, reason = "sends a command by its selector")]
    pub fn perform_click(&self) {
        // SAFETY: every view takes a command by its selector.
        let (): () = unsafe { msg_send![&*self.view, doCommandBySelector: sel!(performClick:)] };
    }
}

impl Drop for SwallowingHolder {
    #[expect(unsafe_code, reason = "unlinks the responder it set")]
    fn drop(&mut self) {
        // SAFETY: no responder is named, so nothing can dangle.
        unsafe { self.view.setNextResponder(None) };
    }
}

extern "C-unwind" fn swallow(
    _: &NSView,
    _: Sel,
    _: Sel,
) {
}

#[expect(unsafe_code, reason = "declares a view class that keeps every command")]
fn class() -> Option<&'static AnyClass> {
    let mut builder = ClassBuilder::new(c"CrowbarSwallowingHolder", NSView::class())?;
    let method: extern "C-unwind" fn(_, _, _) = swallow;
    // SAFETY: the function's signature is the selector's.
    unsafe { builder.add_method(sel!(doCommandBySelector:), method) };
    Some(builder.register())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_declared_class_answers_commands_itself_and_is_declared_once() {
        let declared = class().expect("declared");
        let command = sel!(doCommandBySelector:);
        let own = declared.instance_method(command).map(std::ptr::from_ref);
        let inherited = NSView::class()
            .instance_method(command)
            .map(std::ptr::from_ref);
        assert_ne!(own, inherited);
        assert!(class().is_none(), "a second declaration");
    }
}
