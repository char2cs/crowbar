#[must_use]
pub fn closed_for_room(names: &[String]) -> Option<String> {
    match names {
        [] => None,
        [only] => Some(format!("Closed {only} to stay within the open tab limit.")),
        many => Some(format!(
            "Closed {} tabs to stay within the open tab limit.",
            many.len()
        )),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_toast_names_one_tab_and_counts_several() {
        let one = "Closed a.rs to stay within the open tab limit.";
        let two = "Closed 2 tabs to stay within the open tab limit.";
        let cases = [
            (vec![], None),
            (vec!["a.rs"], Some(one)),
            (vec!["a", "b"], Some(two)),
        ];
        for (closed, said) in cases {
            let names: Vec<_> = closed.into_iter().map(str::to_owned).collect();
            assert_eq!(closed_for_room(&names).as_deref(), said);
        }
    }
}
