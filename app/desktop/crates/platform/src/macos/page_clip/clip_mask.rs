use objc2::DefinedClass as _;
use objc2::rc::Retained;
use objc2_core_foundation::CGSize;
use objc2_quartz_core::{CAShapeLayer, kCAFillRuleEvenOdd};

use crate::macos::clip_shape::ClipShape;
use crate::macos::page_clip::PageClip;

impl PageClip {
    pub fn set_shape(
        &self,
        shape: ClipShape,
    ) {
        if self.0.ivars().shape.replace(shape) != shape {
            self.mask();
        }
    }

    #[expect(unsafe_code, reason = "sets a layer mask")]
    pub(super) fn mask(&self) {
        let Some(layer) = self.0.layer() else {
            return;
        };
        let mask = mask_of(self.0.ivars().shape.get(), self.0.frame().size);
        // SAFETY: the mask is a new layer with no superlayer.
        unsafe { layer.setMask(mask.as_deref().map(|mask| &**mask)) };
    }
}

// PLATFORM: macos a mask costs an offscreen pass, so a plain rectangle wears none.
#[expect(unsafe_code, reason = "reads QuartzCore's fill rule")]
fn mask_of(
    shape: ClipShape,
    size: CGSize,
) -> Option<Retained<CAShapeLayer>> {
    (shape != ClipShape::default()).then(|| {
        let mask = CAShapeLayer::new();
        // SAFETY: the fill rule is a constant string QuartzCore owns.
        mask.setFillRule(unsafe { kCAFillRuleEvenOdd });
        mask.setPath(Some(&shape.outline(size)));
        mask
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_shaped_clip_wears_a_mask_of_its_outline() {
        let size = CGSize::new(200.0, 100.0);
        let rounded = ClipShape {
            corners: [10.0, 0.0, 0.0, 10.0],
            hole: None,
        };
        let cases = [
            (ClipShape::default(), false, "a plain rectangle"),
            (rounded, true, "rounded corners"),
        ];
        for (shape, masked, why) in cases {
            let mask = mask_of(shape, size);
            assert_eq!(mask.is_some(), masked, "{why}");
            let path = mask.and_then(|mask| mask.path());
            assert_eq!(path.is_some(), masked, "{why}: outline");
        }
    }
}
