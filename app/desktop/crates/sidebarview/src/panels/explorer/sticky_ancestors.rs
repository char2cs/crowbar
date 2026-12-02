mod beneath_stack;

pub(crate) use beneath_stack::BeneathStack;

#[expect(
    clippy::cast_possible_truncation,
    clippy::cast_sign_loss,
    reason = "a scroll offset in rows is non-negative and far below usize"
)]
fn rows_past(
    scrolled: f32,
    row_height: f32,
) -> usize {
    (scrolled / row_height).max(0.0) as usize
}

pub(crate) fn top_row(
    scrolled: f32,
    (row_height, count): (f32, usize),
) -> usize {
    rows_past(scrolled, row_height).min(count.saturating_sub(1))
}

pub(crate) fn sticky_ancestors(
    depths: &[u8],
    top: usize,
) -> Vec<usize> {
    let Some(&depth) = depths.get(top) else {
        return Vec::new();
    };
    let mut pinned = Vec::new();
    let (mut wanted, mut above) = (depth, top);
    while let Some(at) = depths
        .get(..above)
        .and_then(|rows| rows.iter().rposition(|&candidate| candidate < wanted))
    {
        pinned.push(at);
        (wanted, above) = (depths.get(at).copied().unwrap_or(0), at);
    }
    pinned.reverse();
    pinned
}

#[cfg(test)]
mod tests {
    use super::*;

    const DEPTHS: [u8; 6] = [0, 1, 2, 2, 1, 0];

    #[test]
    fn the_row_at_the_top_pins_each_folder_it_sits_in_outermost_first() {
        let cases: [(usize, &[usize]); 5] =
            [(0, &[]), (1, &[0]), (3, &[0, 1]), (4, &[0]), (5, &[])];
        for (top, want) in cases {
            assert_eq!(sticky_ancestors(&DEPTHS, top), want, "top {top}");
        }
    }

    #[test]
    fn the_top_row_is_the_first_whose_bottom_is_past_the_scroll() {
        let cases = [
            (0.0, 0),
            (-4.0, 0),
            (25.9, 0),
            (26.0, 1),
            (60.0, 2),
            (900.0, 5),
        ];
        for (scrolled, want) in cases {
            assert_eq!(top_row(scrolled, (26.0, DEPTHS.len())), want, "{scrolled}");
        }
    }
}
