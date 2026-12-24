#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum HaltReason {
    LayoutNewer,
    LayoutUnreadable,
    LedgerCorrupt,
    IoFailed,
    PlanFailed,
    PreflightFailed,
    StepFailed,
    VerifyFailed,
    NoImplementation,
    HomeUnwritable,
    AlreadyRunning,
    Other,
}

impl HaltReason {
    pub(crate) fn from_code(code: Option<&str>) -> Self {
        match code {
            Some("layout_newer") => Self::LayoutNewer,
            Some("layout_unreadable") => Self::LayoutUnreadable,
            Some("ledger_corrupt") => Self::LedgerCorrupt,
            Some("io_failed") => Self::IoFailed,
            Some("plan_failed") => Self::PlanFailed,
            Some("preflight_failed") => Self::PreflightFailed,
            Some("step_failed") => Self::StepFailed,
            Some("verify_failed") => Self::VerifyFailed,
            Some("no_implementation") => Self::NoImplementation,
            Some("home_unwritable") => Self::HomeUnwritable,
            Some("already_running") => Self::AlreadyRunning,
            _ => Self::Other,
        }
    }

    pub(crate) fn explanation(&self) -> &'static str {
        match self {
            Self::LayoutNewer => {
                "Your data was written by a newer version of Crowbar. Install the latest version to open it."
            },
            Self::LayoutUnreadable => {
                "Crowbar cannot read the layout of your data folder. Restore it from a backup."
            },
            Self::LedgerCorrupt => {
                "The record of finished upgrades is damaged. Restore your data from a backup."
            },
            Self::IoFailed => {
                "Crowbar could not read or write your data folder. Check its permissions and free disk space."
            },
            Self::PlanFailed => "Crowbar could not work out how to upgrade your data.",
            Self::PreflightFailed => {
                "A check before upgrading your data failed, so nothing was changed."
            },
            Self::StepFailed => {
                "An upgrade step failed. Your data was backed up before it started."
            },
            Self::VerifyFailed => {
                "The upgraded data did not pass its check. Your data was backed up before it started."
            },
            Self::NoImplementation => {
                "This version of Crowbar cannot perform a step your data needs. Install the latest version."
            },
            Self::HomeUnwritable => {
                "Crowbar cannot write to its data folder. Check the permissions and free disk space of the folder named below."
            },
            Self::AlreadyRunning => {
                "Crowbar is already running with the data folder named below. Use the window that is already open."
            },
            Self::Other => "Crowbar's background service stopped before it finished starting.",
        }
    }

    pub(crate) fn afterwards(&self) -> &'static str {
        if *self == Self::AlreadyRunning {
            return "This second copy can be closed.";
        }
        "Quit Crowbar, fix the cause, and open it again."
    }

    pub(crate) fn has_log(&self) -> bool {
        !matches!(self, Self::HomeUnwritable | Self::AlreadyRunning)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn known_codes_explain_themselves_and_others_share_one_explanation() {
        const CASES: &[(Option<&str>, bool)] = &[
            (Some("layout_newer"), true),
            (Some("layout_unreadable"), true),
            (Some("ledger_corrupt"), true),
            (Some("io_failed"), true),
            (Some("plan_failed"), true),
            (Some("preflight_failed"), true),
            (Some("step_failed"), true),
            (Some("verify_failed"), true),
            (Some("no_implementation"), true),
            (Some("home_unwritable"), true),
            (Some("already_running"), true),
            (Some("brand_new"), false),
            (None, false),
        ];
        let generic = HaltReason::Other.explanation();
        for &(code, known) in CASES {
            let reason = HaltReason::from_code(code);
            assert_eq!(reason.explanation() != generic, known, "{code:?}");
            let logged = !matches!(code, Some("home_unwritable" | "already_running"));
            assert_eq!(reason.has_log(), logged, "{code:?}");
        }
    }
}
