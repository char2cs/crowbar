#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct Rest {
    drawings: u64,
    times: u64,
}

impl Rest {
    #[must_use]
    pub fn times(self) -> u64 {
        self.times
    }

    #[must_use]
    pub fn drawings(self) -> u64 {
        self.drawings
    }

    pub fn draw(&mut self) {
        self.drawings += 1;
    }

    pub fn arrive(
        &mut self,
        after: u64,
    ) {
        if after != self.drawings {
            return;
        }
        self.times += 1;
        tracing::info!(times = self.times, "at rest");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_last_drawing_leads_to_rest() {
        let mut rest = Rest::default();
        rest.draw();
        let first = rest.drawings();
        rest.draw();
        for (after, times) in [(first, 0), (rest.drawings(), 1)] {
            rest.arrive(after);
            assert_eq!(rest.times(), times);
        }
    }
}
