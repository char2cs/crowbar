use std::sync::Arc;

use gpui::{Bounds, ContentMask, Corners, Pixels, RenderImage, Window, point, px, size};
use image::{Frame, RgbaImage};
use panehost::FrozenPage;
use webview::Snapshot;

use crate::panes::surface::content::setting::single_precision::single_precision;

pub(super) fn render_image(shot: &Snapshot) -> Option<Arc<RenderImage>> {
    let pixels = RgbaImage::from_raw(shot.width, shot.height, shot.bgra.clone())?;
    Some(Arc::new(RenderImage::new([Frame::new(pixels)])))
}

fn bounds_of(bounds: webview::Bounds) -> Bounds<Pixels> {
    Bounds {
        origin: point(
            px(single_precision(bounds.x)),
            px(single_precision(bounds.y)),
        ),
        size: size(
            px(single_precision(bounds.width)),
            px(single_precision(bounds.height)),
        ),
    }
}

fn around(
    clip: webview::Bounds,
    hole: Option<webview::Bounds>,
) -> Vec<webview::Bounds> {
    let Some(hole) = hole else {
        return vec![clip];
    };
    let (left, top) = (clip.x + hole.x, clip.y + hole.y);
    let (right, bottom) = (left + hole.width, top + hole.height);
    let strips = [
        (clip.x, clip.y, clip.width, top - clip.y),
        (clip.x, bottom, clip.width, clip.y + clip.height - bottom),
        (clip.x, top, left - clip.x, hole.height),
        (right, top, clip.x + clip.width - right, hole.height),
    ];
    let strips = strips
        .into_iter()
        .map(|(x, y, width, height)| webview::Bounds {
            x,
            y,
            width,
            height,
        });
    strips
        .filter(|strip| strip.width > 0.0 && strip.height > 0.0)
        .collect()
}

fn corners_of(corners: webview::Corners) -> Corners<Pixels> {
    Corners {
        top_left: px(single_precision(corners.top_left)),
        top_right: px(single_precision(corners.top_right)),
        bottom_right: px(single_precision(corners.bottom_right)),
        bottom_left: px(single_precision(corners.bottom_left)),
    }
}

pub(super) fn paint_page(
    page: &FrozenPage,
    image: &Arc<RenderImage>,
    window: &mut Window,
) {
    for strip in around(page.at.bounds, page.hole) {
        paint_strip(page, (strip, Arc::clone(image)), window);
    }
}

fn paint_strip(
    page: &FrozenPage,
    (strip, image): (webview::Bounds, Arc<RenderImage>),
    window: &mut Window,
) {
    let mask = ContentMask {
        bounds: bounds_of(strip),
    };
    let painted = window.with_content_mask(Some(mask), |window| paint_in(page, image, window));
    if let Err(error) = painted {
        tracing::warn!(%error, "a frozen page's picture could not be painted");
    }
}

fn paint_in(
    page: &FrozenPage,
    image: Arc<RenderImage>,
    window: &mut Window,
) -> anyhow::Result<()> {
    let (clip, shown) = (bounds_of(page.at.bounds), bounds_of(page.at.page));
    window.paint_image(clip, shown, corners_of(page.at.corners), image, 0, false)
}

#[cfg(test)]
mod tests {
    use super::*;

    const CLIP: webview::Bounds = webview::Bounds {
        x: 100.0,
        y: 40.0,
        width: 200.0,
        height: 300.0,
    };

    const fn rect(
        x: f64,
        y: f64,
        width: f64,
        height: f64,
    ) -> webview::Bounds {
        webview::Bounds {
            x,
            y,
            width,
            height,
        }
    }

    type Case = (&'static str, Option<webview::Bounds>, Vec<webview::Bounds>);

    #[test]
    fn the_picture_is_drawn_everywhere_but_the_handle_s_hole() {
        let cases: [Case; 3] = [
            ("no hole", None, vec![CLIP]),
            (
                "a hole on the top edge",
                Some(rect(65.0, 0.0, 69.0, 11.0)),
                vec![
                    rect(100.0, 51.0, 200.0, 289.0),
                    rect(100.0, 40.0, 65.0, 11.0),
                    rect(234.0, 40.0, 66.0, 11.0),
                ],
            ),
            (
                "a hole in the corner",
                Some(rect(160.0, 0.0, 40.0, 21.0)),
                vec![
                    rect(100.0, 61.0, 200.0, 279.0),
                    rect(100.0, 40.0, 160.0, 21.0),
                ],
            ),
        ];
        for (what, hole, strips) in cases {
            assert_eq!(around(CLIP, hole), strips, "{what}");
        }
    }

    #[test]
    fn a_picture_becomes_an_image_of_its_own_size_or_none_when_torn() {
        let shot = Snapshot::new((2, 1), vec![1, 2, 3, 255, 4, 5, 6, 128]).unwrap();
        let image = render_image(&shot).unwrap();
        assert_eq!(image.size(0), size(2.into(), 1.into()));
        assert_eq!(image.as_bytes(0), Some(&shot.bgra[..]), "kept as it came");
        let torn = Snapshot {
            width: 3,
            height: 1,
            bgra: vec![0; 4],
        };
        assert!(render_image(&torn).is_none());
    }
}
