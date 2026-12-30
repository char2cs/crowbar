use crate::schema::control::number::NumberRange;

impl NumberRange {
    #[must_use]
    pub fn min(&self) -> f64 {
        self.min
    }

    #[must_use]
    pub fn max(&self) -> f64 {
        self.max
    }

    #[must_use]
    pub fn step(&self) -> f64 {
        self.step
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_range_tells_its_ends_and_its_step() {
        let range = NumberRange::new(8.0, 32.0, 0.5);
        assert_eq!((range.min(), range.max(), range.step()), (8.0, 32.0, 0.5));
    }
}
