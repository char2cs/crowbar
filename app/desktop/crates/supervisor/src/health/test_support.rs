pub(crate) const OK: &str =
    r#"{"success":true,"data":{"chatDeadLetters":0,"pid":4242,"status":"ok","version":"0.1.0"}}"#;

pub(crate) const MIGRATING: &str = r#"{"success":true,"data":{"status":"migrating","version":"0.1.0","pid":4242,"detail":{"phase":"pre-open","step":{"number":2,"name":"workspace-paths-table"},"index":1,"total":5}}}"#;

pub(crate) const HALTED: &str = r#"{"success":true,"data":{"status":"halted","version":"0.1.0","pid":4242,"detail":{"reason":"layout_newer","message":"this home is at layout 9 but this Crowbar only knows layout 0: run a newer Crowbar","layout":9,"known":0}}}"#;
