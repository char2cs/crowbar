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
}
