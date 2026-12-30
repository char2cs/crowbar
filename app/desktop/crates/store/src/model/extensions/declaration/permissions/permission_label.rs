const ANY: &str = "*";

pub(crate) fn permission_label(capability: &str) -> String {
    match capability.split_once(':') {
        Some(("process", ANY)) => "Run any program".to_owned(),
        Some(("net", ANY)) => "Call any web address".to_owned(),
        Some(("use", ANY)) => "Use what other extensions offer".to_owned(),
        Some(("process", program)) => format!("Run {program}"),
        Some(("net", host)) => format!("Connect to {host}"),
        Some(("use", interface)) => format!("Use {interface}"),
        _ => fixed_label(capability),
    }
}

fn fixed_label(capability: &str) -> String {
    match capability {
        "fs:read" => "Read files in your Spaces",
        "fs:read-write" => "Read and change files in your Spaces",
        "agents:start" => "Start and move agents",
        "mcp" => "Give agents its tools",
        "secret" => "Store secrets in your keychain",
        "agents:background" => "Start chats in the background",
        "threads:read" => "Read the chats of the Space",
        "web-return" => "Hear back from your browser",
        "instructions" => "Instructions for agents",
        other => other,
    }
    .to_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_capability_reads_as_the_label_review_gives_it() {
        let cases = [
            ("process:git", "Run git"),
            ("net:github.com", "Connect to github.com"),
            (
                "use:crowbar:forge/hosting@1.0.0",
                "Use crowbar:forge/hosting@1.0.0",
            ),
            ("fs:read", "Read files in your Spaces"),
            ("fs:read-write", "Read and change files in your Spaces"),
            ("agents:start", "Start and move agents"),
            ("mcp", "Give agents its tools"),
            ("secret", "Store secrets in your keychain"),
            ("later:thing", "later:thing"),
            ("process:*", "Run any program"),
            ("net:*", "Call any web address"),
            ("use:*", "Use what other extensions offer"),
            ("agents:background", "Start chats in the background"),
            ("threads:read", "Read the chats of the Space"),
            ("web-return", "Hear back from your browser"),
            ("instructions", "Instructions for agents"),
        ];
        for (capability, label) in cases {
            assert_eq!(permission_label(capability), label, "{capability}");
        }
    }
}
