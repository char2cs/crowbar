mod answer;
mod handshake;

pub use handshake::Handshake;

pub const UPDATE_THIS_HOST: &str = "Update Crowbar on this host";

const CLIENT_REVISION: u32 = 1;
const CLIENT_FEATURES: [&str; 2] = ["pane-modal", "constraints"];
const HELLO_PATH: &str = "/v1/hello";

pub fn hello_target() -> String {
    let features = CLIENT_FEATURES.join(",");
    format!("{HELLO_PATH}?client-revision={CLIENT_REVISION}&features={features}")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_hello_names_the_revision_and_features_the_app_understands() {
        assert_eq!(
            hello_target(),
            "/v1/hello?client-revision=1&features=pane-modal,constraints"
        );
    }
}
