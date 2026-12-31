pub(crate) const CONNECT: &str = "connect";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Decision {
    Connect,
    Cancel,
}

impl Decision {
    pub(crate) fn of(button: &str) -> Self {
        if button == CONNECT {
            return Self::Connect;
        }
        Self::Cancel
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_connect_connects() {
        const CASES: [(&str, Decision); 3] = [
            (CONNECT, Decision::Connect),
            ("cancel", Decision::Cancel),
            ("", Decision::Cancel),
        ];
        for (button, wanted) in CASES {
            assert_eq!(Decision::of(button), wanted, "{button}");
        }
    }
}
