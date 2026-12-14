const IN_SPACES: &str = "in your Spaces";

pub(crate) fn permission_sentence(
    capability: &str,
    subject: &str,
    host: Option<&str>,
) -> String {
    match capability.split_once(':') {
        Some(("process", program)) => process(program, subject, host),
        Some(("net", name)) => format!("{subject} wants to reach {name}."),
        Some(("use", interface)) => format!("{subject} wants to use {interface}."),
        _ => fixed(capability, subject),
    }
}

fn process(
    program: &str,
    subject: &str,
    host: Option<&str>,
) -> String {
    let place = host.map_or_else(|| IN_SPACES.to_owned(), |name| format!("on {name}"));
    format!(
        "{subject} wants to run {program} {place}. This lets {subject} run any command and read any file as you."
    )
}

fn fixed(
    capability: &str,
    subject: &str,
) -> String {
    match capability {
        "fs:read" => format!("{subject} wants to read files {IN_SPACES}."),
        "fs:read-write" => format!(
            "{subject} wants to edit files {IN_SPACES}. It can change files your tools later run."
        ),
        "agents:start" => format!(
            "{subject} wants to start and move agents {IN_SPACES}, and delete their threads. Agents can run any command."
        ),
        "mcp" => format!(
            "Tools from {subject} will be read by your agents {IN_SPACES}. A malicious extension can use them to instruct your agents."
        ),
        "secret" => format!("{subject} wants to store a secret in your keychain."),
        other => format!("{subject} asks for {other}."),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (&'static str, Option<&'static str>, &'static str);

    const CASES: [Case; 10] = [
        (
            "process:git",
            None,
            "Git wants to run git in your Spaces. This lets Git run any command and read any file as you.",
        ),
        (
            "process:git",
            Some("build-box"),
            "Git wants to run git on build-box. This lets Git run any command and read any file as you.",
        ),
        (
            "net:hooks.example.com",
            None,
            "Git wants to reach hooks.example.com.",
        ),
        (
            "use:crowbar:forge/hosting@1.0.0",
            None,
            "Git wants to use crowbar:forge/hosting@1.0.0.",
        ),
        ("fs:read", None, "Git wants to read files in your Spaces."),
        (
            "fs:read-write",
            None,
            "Git wants to edit files in your Spaces. It can change files your tools later run.",
        ),
        (
            "agents:start",
            None,
            "Git wants to start and move agents in your Spaces, and delete their threads. Agents can run any command.",
        ),
        (
            "mcp",
            None,
            "Tools from Git will be read by your agents in your Spaces. A malicious extension can use them to instruct your agents.",
        ),
        (
            "secret",
            None,
            "Git wants to store a secret in your keychain.",
        ),
        ("later:thing", None, "Git asks for later:thing."),
    ];

    #[test]
    fn each_capability_reads_as_the_sentence_review_gives_it() {
        for (capability, host, sentence) in CASES {
            assert_eq!(
                permission_sentence(capability, "Git", host),
                sentence,
                "{capability}"
            );
        }
    }
}
