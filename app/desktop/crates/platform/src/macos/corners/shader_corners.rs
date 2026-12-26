use block2::RcBlock;
use objc2::runtime::{AnyClass, AnyObject};
use objc2::{ffi, msg_send, sel};
use objc2_foundation::NSString;
use objc2_metal::{MTLCopyAllDevices, MTLCreateSystemDefaultDevice};

use crate::macos::runtime::replace;

const PATCH: &str = include_str!("continuous_corners.patch");

pub fn draw_continuous_corners() {
    let devices = MTLCopyAllDevices().to_vec().into_iter();
    for device in devices.chain(MTLCreateSystemDefaultDevice()) {
        let object: &AnyObject = (*device).as_ref();
        swap_compiler(object.class());
    }
}

#[expect(unsafe_code, reason = "installs a block as a method")]
fn swap_compiler(class: &AnyClass) {
    let block = RcBlock::new(compile);
    let block = RcBlock::as_ptr(&block).cast::<AnyObject>();
    // SAFETY: the block takes the method's receiver and arguments, and the runtime copies it.
    let with = unsafe { ffi::imp_implementationWithBlock(block) };
    let names = (
        sel!(newLibraryWithSource:options:error:),
        sel!(crowbarNewLibraryWithSource:options:error:),
    );
    replace(class, names, with);
}

#[expect(
    unsafe_code,
    reason = "reads the source and calls the method this one replaced"
)]
fn compile(
    device: *mut AnyObject,
    source: *mut NSString,
    options: *mut AnyObject,
    error: *mut *mut AnyObject,
) -> *mut AnyObject {
    // SAFETY: Metal is called with a live source string.
    let source = unsafe { &*source };
    let rewritten = patched(&source.to_string(), PATCH);
    if rewritten.is_none() {
        tracing::warn!("a shader source does not match the corner patch");
    }
    let rewritten = rewritten.map(|text| NSString::from_str(&text));
    let source = rewritten.as_deref().unwrap_or(source);
    // SAFETY: the kept method is the original, with the same signature.
    unsafe {
        msg_send![
            device,
            crowbarNewLibraryWithSource: source,
            options: options,
            error: error,
        ]
    }
}

fn patched(
    source: &str,
    patch: &str,
) -> Option<String> {
    patch
        .split("\n@@")
        .skip(1)
        .try_fold(source.to_owned(), |source, hunk| with_hunk(&source, hunk))
}

fn with_hunk(
    source: &str,
    hunk: &str,
) -> Option<String> {
    let before = side(hunk, '+');
    let after = side(hunk, '-');
    (source.matches(&before).count() == 1).then(|| source.replacen(&before, &after, 1))
}

fn side(
    hunk: &str,
    dropped: char,
) -> String {
    let kept = hunk
        .lines()
        .skip(1)
        .filter(|line| !line.starts_with(dropped));
    kept.flat_map(|line| [line.get(1..).unwrap_or_default(), "\n"])
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_source_that_is_not_gpui_s_is_left_as_it_is() {
        assert_eq!(patched("kernel void k() {}", PATCH), None);
    }

    const SAMPLE: &str = "--- a\n+++ b\n@@ -1,3 +1,3 @@\n keep\n-round\n+smooth\n \n";

    #[test]
    fn a_hunk_applies_only_where_it_matches_exactly_once() {
        const CASES: [(&str, Option<&str>); 3] = [
            (
                "top\nkeep\nround\n\nend\n",
                Some("top\nkeep\nsmooth\n\nend\n"),
            ),
            ("top\nkeep\nsquare\n\n", None),
            ("keep\nround\n\nkeep\nround\n\n", None),
        ];
        for (source, expected) in CASES {
            assert_eq!(patched(source, SAMPLE).as_deref(), expected, "{source}");
        }
    }
}
