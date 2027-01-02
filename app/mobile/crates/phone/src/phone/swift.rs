mod alike;
pub mod ear;
pub mod heard;
pub mod said;
pub mod shell_voice;
pub mod voice;

#[cfg(test)]
mod tests {
    use serde_json::Value;
    use ui::IconName;

    const CONTRACT: &str = include_str!("../../../../Tests/Contract/sheet.json");

    #[test]
    fn an_icon_that_only_swift_names_is_there() {
        let known = IconName::ALL.iter().map(|icon| icon.symbol());
        let known: Vec<_> = known.map(Value::from).collect();
        let contract: Value = serde_json::from_str(CONTRACT).unwrap();
        let own = contract["ownSymbols"].as_array().unwrap();
        for name in own {
            assert!(known.contains(name), "{name}");
        }
    }

    #[test]
    fn the_patterns_swift_brings_are_those_a_row_can_have() {
        let mut known: Vec<_> = ui::FlickerSpinner::patterns().map(Value::from).collect();
        known.sort_by_key(ToString::to_string);
        let contract: Value = serde_json::from_str(CONTRACT).unwrap();
        assert_eq!(contract["dotPatterns"].as_array().unwrap(), &known);
    }
}
