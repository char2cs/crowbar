pub(crate) fn permission_label(capability: &str) -> String {
    match capability.split_once(':') {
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
        other => other,
    }
    .to_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_capability_reads_as_the_label_the_permissions_page_gives() {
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
        ];
        for (capability, label) in cases {
            assert_eq!(permission_label(capability), label, "{capability}");
        }
    }
}
