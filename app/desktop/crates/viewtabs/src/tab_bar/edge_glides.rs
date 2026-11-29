use std::time::Instant;

use ui::{CubicBezier, Glide, Motion, timing};

#[derive(Debug, Clone, Copy)]
pub(crate) struct EdgeGlides {
    left: Glide,
    right: Glide,
}

impl EdgeGlides {
    pub(crate) fn resting((left, right): (f32, f32)) -> Self {
        let glide = |to| Glide::resting(to, timing::DEFAULT, CubicBezier::EASE_OUT);
        Self {
            left: glide(left),
            right: glide(right),
        }
    }

    pub(crate) fn aim(
        &mut self,
        (left, right): (f32, f32),
        (now, motion): (Instant, Motion),
    ) {
        go(&mut self.left, left, (now, motion));
        go(&mut self.right, right, (now, motion));
    }

    pub(crate) fn value(
        &self,
        (now, motion): (Instant, Motion),
    ) -> (f32, f32) {
        (self.left.value(now, motion), self.right.value(now, motion))
    }

    pub(crate) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.left.is_running(now, motion) || self.right.is_running(now, motion)
    }
}

fn go(
    glide: &mut Glide,
    target: f32,
    (now, motion): (Instant, Motion),
) {
    glide.go_to(target, now, motion);
    if motion.is_reduced() {
        glide.snap(target);
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    #[test]
    fn an_aimed_side_eases_there_and_jumps_there_under_reduced_motion() {
        let start = Instant::now();
        let soon = start + Duration::from_millis(40);
        let cases = [(Motion::default(), false), (Motion::reduced(), true)];
        for (motion, there) in cases {
            let mut glides = EdgeGlides::resting((0.0, 0.0));
            glides.aim((1.0, 0.0), (start, motion));
            let (left, right) = glides.value((soon, motion));
            assert_eq!(
                ((left - 1.0).abs() < 0.001, right),
                (there, 0.0),
                "{motion:?}: {left}"
            );
        }
    }
}
