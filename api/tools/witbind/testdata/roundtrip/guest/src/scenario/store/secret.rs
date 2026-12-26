use crate::check::{Outcome, check};
use crate::crowbar::extension::secret;

pub fn run() -> Outcome {
    check("secret.get", secret::get("name"), Ok(Some("v".to_string())))?;
    check("secret.get-absent", secret::get("absent"), Ok(None))?;
    check("secret.set", secret::set("name", "value"), Ok(()))?;
    check("secret.delete", secret::delete("name"), Ok(()))
}
