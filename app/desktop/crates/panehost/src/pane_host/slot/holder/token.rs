use crate::error::Result;

const TOKEN_BYTES: usize = 16;

#[derive(Clone, Default)]
pub(crate) struct Token(String);

impl std::fmt::Debug for Token {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Token").finish_non_exhaustive()
    }
}

impl Token {
    pub(crate) fn random() -> Result<Self> {
        let mut bytes = [0; TOKEN_BYTES];
        getrandom::fill(&mut bytes)?;
        Ok(Self(format!("{:032x}", u128::from_ne_bytes(bytes))))
    }

    pub(crate) fn as_str(&self) -> &str {
        &self.0
    }

    pub(crate) fn matches(
        &self,
        sent: &str,
    ) -> bool {
        !self.0.is_empty() && self.0 == sent
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_token_matches_only_itself_and_is_never_printed() {
        let token = Token::random().unwrap();
        let other = Token::random().unwrap();
        assert_eq!(
            (
                token.as_str().len(),
                token.matches(token.as_str()),
                token.matches(other.as_str()),
                Token::default().matches(""),
            ),
            (32, true, false, false)
        );
        assert_eq!(format!("{token:?}"), "Token { .. }");
    }
}
