use objc2::ffi;
use objc2::runtime::{AnyClass, Imp, Sel};

#[expect(unsafe_code, reason = "adds and replaces methods of a live class")]
pub(crate) fn replace(
    class: &AnyClass,
    (name, kept): (Sel, Sel),
    with: Imp,
) {
    if class.instance_method(kept).is_some() {
        return;
    }
    let Some(original) = class.instance_method(name) else {
        return;
    };
    let class = std::ptr::from_ref(class).cast_mut();
    // SAFETY: a live method has a type encoding that lives as long as it.
    let types = unsafe { ffi::method_getTypeEncoding(original) };
    // SAFETY: the implementation and encoding are the original method's own.
    let added = unsafe { ffi::class_addMethod(class, kept, original.implementation(), types) };
    if added.as_bool() {
        // SAFETY: the replacement has the method's signature and type encoding.
        unsafe { ffi::class_replaceMethod(class, name, with, types) };
    }
}

#[expect(unsafe_code, reason = "a method is installed as an untyped pointer")]
pub(crate) fn untyped(method: *const ()) -> Imp {
    // SAFETY: both are function pointers; the runtime calls it with its method's signature.
    unsafe { std::mem::transmute::<*const (), Imp>(method) }
}

#[cfg(test)]
mod tests {
    use objc2::rc::Retained;
    use objc2::runtime::{ClassBuilder, NSObject};
    use objc2::{ClassType as _, msg_send, sel};

    use super::*;

    extern "C-unwind" fn one(
        _: &NSObject,
        _: Sel,
    ) -> usize {
        1
    }

    extern "C-unwind" fn two(
        _: &NSObject,
        _: Sel,
    ) -> usize {
        2
    }

    #[test]
    #[expect(unsafe_code, reason = "declares a class and messages it")]
    fn a_replaced_method_answers_and_the_original_is_kept_once_for_its_subclasses_too() {
        let mut builder = ClassBuilder::new(c"CrowbarSwapProbe", NSObject::class()).unwrap();
        // SAFETY: the function's signature is the selector's.
        unsafe { builder.add_method(sel!(answer), one as extern "C-unwind" fn(_, _) -> _) };
        let class = builder.register();
        let below = ClassBuilder::new(c"CrowbarSwapProbeBelow", class).unwrap();
        let below = below.register();
        let with = untyped(two as *const ());

        for class in [class, class, below] {
            replace(class, (sel!(answer), sel!(crowbarAnswer)), with);
        }

        for class in [class, below] {
            // SAFETY: `new` returns an instance of the class just registered.
            let probe: Retained<NSObject> = unsafe { msg_send![class, new] };
            // SAFETY: the selector takes nothing and answers a usize.
            let replaced: usize = unsafe { msg_send![&probe, answer] };
            // SAFETY: the kept selector has the original's signature.
            let kept: usize = unsafe { msg_send![&probe, crowbarAnswer] };
            assert_eq!((replaced, kept), (2, 1), "{class}");
        }
    }
}
