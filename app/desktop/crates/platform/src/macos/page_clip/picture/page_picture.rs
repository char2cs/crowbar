#![expect(
    unsafe_code,
    reason = "WebKit's snapshot call and Core Graphics' bitmap context are unsafe"
)]

use std::cell::Cell;
use std::ffi::c_void;
use std::ptr::null_mut;

use block2::RcBlock;
use objc2::rc::Retained;
use objc2_app_kit::NSImage;
use objc2_core_foundation::{CGPoint, CGRect, CGSize};
use objc2_core_graphics::{
    CGBitmapContextCreate, CGColorSpace, CGContext, CGImage, CGImageAlphaInfo, CGImageByteOrderInfo,
};
use objc2_foundation::NSError;
use objc2_web_kit::WKWebView;

use crate::macos::page_clip::PageClip;
use crate::macos::page_clip::picture::page_pixels::PagePixels;
use crate::macos::page_clip::picture::picture_answer::{PictureAnswer, PictureTaken};

const BYTES_PER_PIXEL: usize = 4;
const BITS_PER_COMPONENT: usize = 8;

type Space = Option<Retained<CGColorSpace>>;

impl PageClip {
    pub fn picture(
        &self,
        done: PictureTaken,
    ) {
        let answer = PictureAnswer::new(done);
        let pages = self.0.subviews();
        let Some(page) = pages
            .iter()
            .find_map(|view| view.downcast::<WKWebView>().ok())
        else {
            return answer.give(None);
        };
        let window = self.0.window();
        let space = window.and_then(|window| window.colorSpace()?.CGColorSpace());
        let waiting = Cell::new(Some((answer, space)));
        let taken = RcBlock::new(move |image: *mut NSImage, _: *mut NSError| {
            waiting
                .take()
                .into_iter()
                .for_each(|waited| draw_apart(image, waited));
        });
        // SAFETY: the page is a live WKWebView on the main thread, and WebKit keeps the block until it answers.
        unsafe { page.takeSnapshotWithConfiguration_completionHandler(None, &taken) };
    }
}

fn draw_apart(
    image: *mut NSImage,
    (answer, space): (PictureAnswer, Space),
) {
    // SAFETY: WebKit hands the handler its image, or nil, and keeps it alive while the handler runs.
    let image = unsafe { image.as_ref() };
    // SAFETY: a null rectangle asks for the image's own size, and no context or hints are needed.
    let drawn = image.and_then(|image| unsafe {
        image.CGImageForProposedRect_context_hints(null_mut(), None, None)
    });
    let Some(drawn) = drawn else {
        return answer.give(None);
    };
    let spawned = std::thread::Builder::new()
        .name("page-picture".into())
        .spawn(move || answer.give(pixels_of(&drawn, space.as_deref())));
    if let Err(error) = spawned {
        tracing::warn!(%error, "no thread could draw the page's picture");
    }
}

fn pixels_of(
    image: &CGImage,
    space: Option<&CGColorSpace>,
) -> Option<PagePixels> {
    let width = u32::try_from(CGImage::width(Some(image))).ok()?;
    let height = u32::try_from(CGImage::height(Some(image))).ok()?;
    let (across, down) = (usize::try_from(width).ok()?, usize::try_from(height).ok()?);
    let stride = across.checked_mul(BYTES_PER_PIXEL)?;
    let mut bgra = vec![0; stride.checked_mul(down)?];
    let device = CGColorSpace::new_device_rgb();
    let space = space.or(device.as_deref())?;
    let order = CGImageAlphaInfo::PremultipliedFirst.0 | CGImageByteOrderInfo::Order32Little.0;
    let memory = bgra.as_mut_ptr().cast::<c_void>();
    // SAFETY: the buffer holds `stride * down` bytes and outlives the context, which is dropped before it is read.
    let context = unsafe {
        CGBitmapContextCreate(
            memory,
            across,
            down,
            BITS_PER_COMPONENT,
            stride,
            Some(space),
            order,
        )
    }?;
    let whole = CGRect::new(
        CGPoint::ZERO,
        CGSize::new(f64::from(width), f64::from(height)),
    );
    CGContext::draw_image(Some(&context), whole, Some(image));
    drop(context);
    Some(PagePixels {
        width,
        height,
        premultiplied_bgra: bgra,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_image_is_drawn_into_premultiplied_bgra_rows() {
        let order = CGImageAlphaInfo::PremultipliedFirst.0 | CGImageByteOrderInfo::Order32Little.0;
        let space = CGColorSpace::new_device_rgb();
        let mut source = [0x10_u8, 0x20, 0x80, 0x80, 0, 0, 0, 0];
        let memory = source.as_mut_ptr().cast::<c_void>();
        // SAFETY: the buffer holds the two pixels the context is told of.
        let context =
            unsafe { CGBitmapContextCreate(memory, 2, 1, 8, 8, space.as_deref(), order) }.unwrap();
        let image = objc2_core_graphics::CGBitmapContextCreateImage(Some(&context)).unwrap();
        let read = pixels_of(&image, space.as_deref()).unwrap();
        assert_eq!((read.width, read.height), (2, 1));
        assert_eq!(read.premultiplied_bgra, source, "the same pixels");
    }
}
