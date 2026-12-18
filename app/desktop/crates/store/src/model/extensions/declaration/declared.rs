mod panel;
pub(crate) use panel::{folders_decl, setting_decl, sidebar_decl, view_decl};
mod content;
pub(crate) use content::{
    attachment_type_decl, block_renderer_decl, icon_source_decl, new_thread_decl,
};
mod command;
pub(crate) use command::{action_decl, command_decl, confirm_decl, opens_decl};
