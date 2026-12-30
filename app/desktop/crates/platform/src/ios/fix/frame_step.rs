use objc2::rc::Retained;
use objc2::runtime::{AnyClass, AnyObject, Sel};
use objc2::{msg_send, sel};
use objc2_metal::{
    MTLCommandBufferStatus, MTLCommandQueue as _, MTLCreateSystemDefaultDevice, MTLDevice as _,
};
use objc2_quartz_core::CAMetalLayer;

use crate::ios::page::uikit_parent::UikitParent;
use crate::macos::apple::{replace, untyped};

pub fn draw_in_step(parent: &UikitParent) {
    let Some((layer, buffer)) = layer(parent).zip(buffer()) else {
        return;
    };
    let present: extern "C-unwind" fn(_, _, _) = present;
    let commit: extern "C-unwind" fn(_, _) = commit;
    replace(
        buffer,
        (sel!(commit), sel!(crowbarCommit)),
        untyped(commit as *const ()),
    );
    replace(
        buffer,
        (sel!(presentDrawable:), sel!(crowbarPresentDrawable:)),
        untyped(present as *const ()),
    );
    layer.setPresentsWithTransaction(true);
}

#[must_use]
pub fn finds_frame_end(parent: &UikitParent) -> bool {
    layer(parent).is_some() && buffer().is_some()
}

fn layer(parent: &UikitParent) -> Option<Retained<CAMetalLayer>> {
    parent.view().layer().downcast().ok()
}

fn buffer() -> Option<&'static AnyClass> {
    let queue = MTLCreateSystemDefaultDevice()?.newCommandQueue()?;
    let buffer = queue.commandBuffer()?;
    let object: &AnyObject = (*buffer).as_ref();
    let methods = [
        sel!(presentDrawable:),
        sel!(commit),
        sel!(waitUntilScheduled),
        sel!(status),
    ];
    let class = object.class();
    let whole = methods
        .into_iter()
        .all(|name| class.instance_method(name).is_some());
    whole.then_some(class)
}

#[expect(unsafe_code, reason = "calls the methods of a live command buffer")]
extern "C-unwind" fn present(
    buffer: &AnyObject,
    _: Sel,
    drawable: &AnyObject,
) {
    // SAFETY: the buffer's own method, takes and returns nothing.
    let () = unsafe { msg_send![buffer, commit] };
    // SAFETY: a committed command buffer answers this selector, which takes and returns nothing.
    let () = unsafe { msg_send![buffer, waitUntilScheduled] };
    // SAFETY: Metal hands over a live drawable, whose `present` takes and returns nothing.
    unsafe { msg_send![drawable, present] }
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
extern "C-unwind" fn commit(
    buffer: &AnyObject,
    _: Sel,
) {
    // SAFETY: every command buffer answers its status.
    let status: MTLCommandBufferStatus = unsafe { msg_send![buffer, status] };
    if is_open(status) {
        // SAFETY: the kept method is the original, with the same signature.
        unsafe { msg_send![buffer, crowbarCommit] }
    }
}

fn is_open(status: MTLCommandBufferStatus) -> bool {
    status == MTLCommandBufferStatus::NotEnqueued || status == MTLCommandBufferStatus::Enqueued
}

#[cfg(test)]
mod tests {
    use objc2::ClassType as _;
    use objc2::rc::Allocated;
    use objc2::runtime::ClassBuilder;
    use objc2_ui_kit::UIView;

    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn only_a_buffer_that_was_not_committed_yet_is_committed() {
        for (status, open) in [
            (MTLCommandBufferStatus::NotEnqueued, true),
            (MTLCommandBufferStatus::Enqueued, true),
            (MTLCommandBufferStatus::Committed, false),
            (MTLCommandBufferStatus::Scheduled, false),
            (MTLCommandBufferStatus::Completed, false),
        ] {
            assert_eq!(is_open(status), open, "{status:?}");
        }
    }

    extern "C-unwind" fn metal(
        _: &AnyClass,
        _: Sel,
    ) -> &'static AnyClass {
        CAMetalLayer::class()
    }

    #[expect(unsafe_code, reason = "declares a class that draws as GPUI's does")]
    fn drawing() -> UikitParent {
        let mut builder = ClassBuilder::new(c"MetalView", UIView::class()).unwrap();
        let method: extern "C-unwind" fn(_, _) -> _ = metal;
        // SAFETY: the function's signature is the selector's.
        unsafe { builder.add_class_method(sel!(layerClass), method) };
        let class = builder.register();
        // SAFETY: the class just registered is a `UIView`.
        let view: Allocated<UIView> = unsafe { msg_send![class, alloc] };
        // SAFETY: `init` of an allocated view returns that view.
        UikitParent::of(unsafe { msg_send![view, init] })
    }

    #[test]
    fn only_a_view_that_draws_with_metal_is_drawn_in_step() {
        let (plain, _) = parentless();
        assert!(!finds_frame_end(&plain), "a plain view has no such layer");
        let parent = drawing();
        assert!(finds_frame_end(&parent));
        draw_in_step(&parent);
        let layer = layer(&parent).unwrap();
        assert!(layer.presentsWithTransaction());
    }
}
