use crate::layout::shape::Shape;

const PHONE: Measures = Measures {
    mark: 132.0,
    letters: (60.0, 62.0),
    margins: (30.0, 22.0),
};
const WIDE: Measures = Measures {
    mark: 150.0,
    letters: (100.0, 100.0),
    margins: (30.0, 24.0),
};
const UPRIGHT: Measures = Measures {
    mark: 150.0,
    letters: (108.0, 108.0),
    margins: (30.0, 24.0),
};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Measures {
    pub(crate) mark: f32,
    pub(crate) letters: (f32, f32),
    pub(crate) margins: (f32, f32),
}

impl Measures {
    pub(crate) fn of(shape: Shape) -> &'static Self {
        match shape {
            Shape::Phone => &PHONE,
            Shape::Wide => &WIDE,
            Shape::Upright => &UPRIGHT,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_letters_grow_with_the_room() {
        const CASES: [(Shape, f32); 3] = [
            (Shape::Phone, 60.0),
            (Shape::Wide, 100.0),
            (Shape::Upright, 108.0),
        ];
        for (shape, wanted) in CASES {
            let (size, _) = Measures::of(shape).letters;
            assert!((size - wanted).abs() < f32::EPSILON, "{shape:?}");
        }
    }
}
