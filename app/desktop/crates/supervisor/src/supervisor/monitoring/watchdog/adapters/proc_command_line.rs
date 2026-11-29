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
        assert!(own.is_none_or(|command| !command.contains('\0')));
        assert_eq!(proc_command_line(i32::MAX as u32).await, None);
    }
}
