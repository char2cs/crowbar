pub(crate) async fn proc_command_line(pid: u32) -> Option<String> {
    let args = tokio::fs::read(format!("/proc/{pid}/cmdline"))
        .await
        .map_err(|e| tracing::trace!("/proc/{pid}/cmdline: {e}"))
        .ok()?;
    let args = args.strip_suffix(&[0]).unwrap_or(&args);
    Some(String::from_utf8_lossy(args).replace('\0', " "))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn a_process_has_a_command_line_only_while_it_exists() {
        let own = proc_command_line(std::process::id()).await;
        let program = std::env::args().next().unwrap();
        let whole = |command: &String| command.starts_with(&program) && !command.contains('\0');
        let served = std::path::Path::new("/proc/self/cmdline").exists();
        assert_eq!(own.as_ref().map(whole), served.then_some(true));
        assert_eq!(proc_command_line(i32::MAX as u32).await, None);
    }
}
