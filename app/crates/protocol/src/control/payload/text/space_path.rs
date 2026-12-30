use crate::control::payload::DocumentPath;
use crate::error::{Error, Result};
use crate::identity::string_id::string_id;

const KIND: &str = "space path";

fn validate(value: &str) -> Result<()> {
    if DocumentPath::new(value)?.is_host() {
        return Err(Error::malformed(KIND, "must be below the Space's root"));
    }
    Ok(())
}

string_id!(SpacePath, validate);

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn stays_below_the_space_root() {
        for ok in ["src/a b.ts", "README.md"] {
            assert!(SpacePath::new(ok).is_ok(), "{ok}");
        }
        for bad in ["", "/etc/passwd", "../secret", "src/../../x", "a\nb"] {
            assert!(SpacePath::new(bad).is_err(), "{bad:?}");
        }
    }
}
