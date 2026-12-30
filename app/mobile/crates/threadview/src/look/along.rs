pub(crate) fn along(at: usize) -> f32 {
    f32::from(u16::try_from(at).unwrap_or(u16::MAX))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_place_in_a_row_is_where_one_stands_when_all_is_at_rest() {
        assert!((along(3) - 3.0).abs() < f32::EPSILON);
        assert!(along(usize::MAX) > 0.0);
    }
}
