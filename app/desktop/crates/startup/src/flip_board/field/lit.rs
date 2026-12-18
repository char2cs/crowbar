#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Lit {
    Lit,
    Dark,
}

impl Lit {
    pub(crate) fn rest(self) -> f32 {
        match self {
            Self::Lit => 1.0,
            Self::Dark => 0.0,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_lit_dot_rests_turned_over() {
        const CASES: &[(Lit, f32)] = &[(Lit::Lit, 1.0), (Lit::Dark, 0.0)];
        for &(lit, rest) in CASES {
            assert!((lit.rest() - rest).abs() < f32::EPSILON, "{lit:?}");
        }
    }
}
