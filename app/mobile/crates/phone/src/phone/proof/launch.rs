const NAME: &str = "-CrowbarProof";
const YES: &str = "1";

pub fn is_asked(arguments: impl IntoIterator<Item = String>) -> bool {
    arguments
        .into_iter()
        .skip_while(|argument| argument != NAME)
        .nth(1)
        .is_some_and(|value| value == YES)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_proof_runs_only_when_it_is_asked_for() {
        const CASES: [(&[&str], bool); 4] = [
            (&["Crowbar", "-CrowbarProof", "1"], true),
            (&["Crowbar", "-CrowbarProof", "0"], false),
            (&["Crowbar", "-CrowbarProof"], false),
            (&["Crowbar", "1"], false),
        ];
        for (arguments, want) in CASES {
            let arguments = arguments.iter().map(ToString::to_string);
            assert_eq!(is_asked(arguments), want);
        }
    }
}
