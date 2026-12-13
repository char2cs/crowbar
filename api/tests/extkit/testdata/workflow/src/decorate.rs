use crate::constrain;
use crate::crowbar::extension::types::{
    ActionState, Badge, Chip, Decoration, Error, Notice, Segment, Subtitle, Target, Tone,
};
use crate::crowbar::extension::{decorations, settings, threads};
use crate::keys::{
    ICON_BOARD, SETTING_BADGES, SURFACE_BADGES, SURFACE_CHIPS, SURFACE_NOTICES, SURFACE_SUBTITLE,
    TOOLTIP_TASKS,
};

const SUBTITLE_PRIORITY: i32 = 10;
const OPEN_BOARD_COMMAND: &str = "workflow.openBoard";
const LOCK_ACTION: &str = "workflow.toggle-lock";

fn segment(text: String, tone: Tone) -> Segment {
    Segment {
        text,
        tone,
        mono: false,
    }
}

pub fn board(folder: &str, key: &str, tasks: u64) -> Result<(), Error> {
    let target = Target::Folder(folder.to_string());
    let open = threads::list(key)?.len();
    let locked = constrain::is_locked(folder)?;
    let subtitle = Decoration::Subtitle(Subtitle {
        segments: vec![segment(
            format!("{tasks} tasks, {open} threads"),
            Tone::Muted,
        )],
        priority: SUBTITLE_PRIORITY,
    });
    decorations::set(&target, SURFACE_SUBTITLE, &[subtitle])?;
    decorations::set(&target, SURFACE_BADGES, &badges(tasks, locked))?;
    Ok(())
}

fn badges(tasks: u64, locked: bool) -> Vec<Decoration> {
    let shown = settings::get(SETTING_BADGES).is_none_or(|value| value != "false");
    if !shown {
        return vec![Decoration::Actions(lock_state(locked))];
    }
    vec![
        Decoration::Badge(Badge {
            icon: Some(ICON_BOARD.to_string()),
            text: Some(tasks.to_string()),
            tone: Tone::Accent,
            tooltip: Some(TOOLTIP_TASKS.to_string()),
            lead: false,
            compact: true,
        }),
        Decoration::Actions(lock_state(locked)),
    ]
}

fn lock_state(locked: bool) -> Vec<ActionState> {
    vec![ActionState {
        id: LOCK_ACTION.to_string(),
        enabled: true,
        checked: Some(locked),
        label: None,
        tooltip: None,
        params: Vec::new(),
    }]
}

pub fn thread(thread: &str, title: &str) -> Result<(), Error> {
    let target = Target::Thread(thread.to_string());
    let chip = Decoration::Chip(Chip {
        icon: Some(ICON_BOARD.to_string()),
        segments: vec![segment(title.to_string(), Tone::Neutral)],
        tooltip: None,
        action: Some(OPEN_BOARD_COMMAND.to_string()),
    });
    let notice = Decoration::Notice(Notice {
        text: format!("Task: {title}"),
        tone: Tone::Neutral,
        action: None,
        turn_id: None,
        params: Vec::new(),
    });
    decorations::set(&target, SURFACE_CHIPS, &[chip])?;
    decorations::set(&target, SURFACE_NOTICES, &[notice])
}
