#[derive(Debug, Clone, PartialEq, Eq)]
pub(super) enum Lines {
    Every(usize),
    Some(Vec<u32>),
}

impl Lines {
    pub(super) fn len(&self) -> usize {
        match self {
            Self::Every(count) => *count,
            Self::Some(indices) => indices.len(),
        }
    }

    pub(super) fn index(
        &self,
        at: usize,
    ) -> Option<usize> {
        match self {
            Self::Every(count) => (at < *count).then_some(at),
            Self::Some(indices) => indices
                .get(at)
                .map(|index| usize::try_from(*index).unwrap_or(usize::MAX)),
        }
    }

    pub(super) fn position(
        &self,
        index: usize,
    ) -> Option<usize> {
        match self {
            Self::Every(count) => (index < *count).then_some(index),
            Self::Some(indices) => {
                let index = u32::try_from(index).ok()?;
                indices.binary_search(&index).ok()
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_line_is_its_own_index_and_the_listed_ones_are_found_both_ways() {
        let cases = [
            (Lines::Every(6), 5, Some(5), Some(5)),
            (Lines::Every(6), 6, None, None),
            (Lines::Some(vec![0, 6]), 0, Some(0), Some(0)),
            (Lines::Some(vec![0, 6]), 1, Some(6), None),
            (Lines::Some(vec![0, 6]), 6, None, Some(1)),
            (Lines::Some(vec![0, 6]), 2, None, None),
            (Lines::Some(vec![0, 6]), 3, None, None),
        ];
        for (lines, at, index, position) in cases {
            assert_eq!(lines.index(at), index, "{lines:?} line {at}");
            assert_eq!(lines.position(at), position, "{lines:?} index {at}");
        }
        assert_eq!(Lines::Every(6).len(), 6);
        assert_eq!(Lines::Some(vec![0, 6]).len(), 2);
    }
}
