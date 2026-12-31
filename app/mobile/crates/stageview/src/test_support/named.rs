use sheet::Symbol;
use ui::IconName;

pub(crate) fn named(marks: &[(IconName, f32)]) -> Vec<(Symbol, f32)> {
    let marks = marks.iter();
    marks
        .map(|(icon, share)| (Symbol::of(*icon), *share))
        .collect()
}
