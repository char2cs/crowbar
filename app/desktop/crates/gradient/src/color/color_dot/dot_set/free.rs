use crate::color::color_dot::{ColorDot, DotSet, Point};
use crate::color::dot_color::dot_color;
use crate::color::harmony::Harmony;

impl DotSet {
    pub fn drag(
        &mut self,
        index: usize,
        at: Point,
    ) {
        if index == 0 {
            return self.place(at);
        }
        let primary = ColorDot::primary(&self.dots).filter(|_| self.harmony == Harmony::Free);
        if let Some((primary, dot)) = primary.zip(self.dots.get_mut(index)) {
            *dot = ColorDot::new(at.clamped(), dot.color());
            self.arrange(primary);
        }
    }

    pub(super) fn widen(
        &mut self,
        primary: Point,
        suggested: Harmony,
    ) {
        if self.harmony != Harmony::Free {
            self.harmony = suggested;
            return;
        }
        let spot = suggested.positions(primary).pop().unwrap_or(primary);
        let (color, _) = dot_color(spot, self.kind, self.lightness());
        self.dots.push(ColorDot::new(spot, color));
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const FIRST: (f64, f64) = (300.0, 171.0);

    fn pair() -> DotSet {
        let mut set = DotSet::default();
        set.place(Point::new(FIRST.0, FIRST.1));
        set.add();
        set
    }

    fn places(set: &DotSet) -> Vec<Point> {
        set.dots().iter().map(|dot| dot.at()).collect()
    }

    #[test]
    fn free_dots_stay_wherever_each_one_is_put() {
        let first = Point::new(FIRST.0, FIRST.1);
        let (second, third) = (Point::new(100.0, 260.0), Point::new(200.0, 60.0));
        let mut set = pair();
        set.cycle_harmony();
        set.cycle_harmony();
        assert_eq!(set.harmony(), Harmony::Free, "after both pairs");

        set.drag(1, second);
        set.add();
        set.drag(2, third);
        set.drag(0, first);
        assert_eq!(places(&set), [first, second, third]);
        assert_eq!(set.harmony(), Harmony::Free, "kept");

        set.remove_primary();
        assert_eq!(places(&set), [second, third], "the others stay");
        assert_eq!(set.harmony(), Harmony::Free, "kept with two");
    }

    #[test]
    fn a_second_dot_in_a_harmony_is_not_dragged_on_its_own() {
        let mut set = pair();
        let before = set.clone();
        set.drag(1, Point::new(100.0, 260.0));
        assert_eq!(set, before, "held by its harmony");
    }
}
