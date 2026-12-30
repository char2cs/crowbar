use gpui::{Pixels, px};

const COLUMNED: Pixels = px(46.0);
const TALL: Pixels = px(52.0);

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum RowShape {
    Columned,
    Tall,
}

impl RowShape {
    pub(crate) fn height(self) -> Pixels {
        match self {
            Self::Columned => COLUMNED,
            Self::Tall => TALL,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_row_with_a_second_line_is_the_tallest() {
        let heights = [RowShape::Columned, RowShape::Tall].map(RowShape::height);
        assert_eq!(heights, [px(46.0), px(52.0)]);
    }
}
