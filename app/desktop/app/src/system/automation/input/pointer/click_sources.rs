#[cfg(test)]
mod test_support;

#[cfg(test)]
mod tests {
    use super::test_support::exempt::EXEMPT;
    use super::test_support::list::SOURCES;

    const HANDLERS: [&str; 3] = [".on_click(", ".on_mouse_down(", "on_any_mouse_down("];
    const TARGETS: [&str; 6] = [
        "click_target",
        "Button::new(",
        "Button::icon_only(",
        "IconButton::new(",
        "Switch::new(",
        "Checkbox::new(",
    ];
    const TEST_MARKER: &str = "#[cfg(test)]";
    const FUNCTION: [&str; 2] = ["fn ", "pub fn "];

    fn starts_function(line: &str) -> bool {
        let head = line.trim_start();
        let head = head.strip_prefix("pub(crate) ").unwrap_or(head);
        let head = head.strip_prefix("pub(super) ").unwrap_or(head);
        let head = head.strip_prefix("async ").unwrap_or(head);
        FUNCTION.iter().any(|start| head.starts_with(start))
    }

    fn registers(body: &[&str]) -> bool {
        let text = body.join("\n");
        TARGETS.iter().any(|marker| text.contains(marker))
    }

    fn first_handler(body: &[&str]) -> Option<usize> {
        body.iter()
            .position(|line| HANDLERS.iter().any(|handler| line.contains(handler)))
    }

    fn unregistered(text: &str) -> Vec<usize> {
        let shipped = text.split(TEST_MARKER).next().unwrap_or_default();
        let lines: Vec<&str> = shipped.lines().collect();
        let mut starts: Vec<usize> = (0..lines.len())
            .filter(|index| starts_function(lines[*index]))
            .collect();
        starts.push(lines.len());
        starts
            .windows(2)
            .filter_map(|span| {
                let body = &lines[span[0]..span[1]];
                let at = first_handler(body)?;
                (!registers(body)).then_some(span[0] + at + 1)
            })
            .collect()
    }

    fn exempt(path: &str) -> bool {
        EXEMPT.iter().any(|(known, _)| *known == path)
    }

    #[test]
    fn scanner_flags_each_function_without_a_target() {
        let cases: [(&str, Vec<usize>); 6] = [
            (
                "fn a() {\n    div().on_click(go).click_target()\n}\n",
                vec![],
            ),
            (
                "fn a() {\n    Button::new(id, label).on_click(go)\n}\n",
                vec![],
            ),
            ("fn a() {\n    div().on_click(go)\n}\n", vec![2]),
            (
                "fn a() {\n    div().click_target()\n}\nfn b() {\n    div().on_mouse_down(m)\n}\n",
                vec![5],
            ),
            (
                "fn a() {}\n#[cfg(test)]\nmod t {\n    fn t() { div().on_click(go) }\n}\n",
                vec![],
            ),
            (
                "fn a() {\n    div().on_click(go)\n}\nfn b() {\n    div().on_click(go)\n}\n",
                vec![2, 5],
            ),
        ];
        for (text, want) in cases {
            assert_eq!(unregistered(text), want, "{text}");
        }
    }

    #[test]
    fn every_click_handler_registers_a_click_target_or_is_justified() {
        let missing: Vec<String> = SOURCES
            .iter()
            .filter(|(path, _)| !exempt(path))
            .flat_map(|(path, text)| {
                unregistered(text)
                    .into_iter()
                    .map(move |line| format!("{path}:{line}"))
            })
            .collect();
        assert!(missing.is_empty(), "no click target: {missing:#?}");
    }

    #[test]
    fn every_exemption_is_still_needed() {
        for (path, reason) in EXEMPT {
            let (_, text) = SOURCES
                .iter()
                .find(|(known, _)| *known == path)
                .unwrap_or_else(|| panic!("{path} is not scanned"));
            assert!(!reason.is_empty(), "{path}");
            assert!(!unregistered(text).is_empty(), "{path} no longer needs it");
        }
    }
}
