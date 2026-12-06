#[derive(Debug)]
pub struct HostToken {
    value: String,
}

impl HostToken {
    pub fn parse(value: &str) -> Option<Self> {
        let is_blank = value.trim().is_empty();
        if is_blank {
            return None;
        }
        Some(Self { value: value.to_owned() })
    }

    pub fn as_str(&self) -> &str {
        &self.value
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rejects_blank_tokens() {
        assert!(HostToken::parse("  ").is_none());
    }
}
