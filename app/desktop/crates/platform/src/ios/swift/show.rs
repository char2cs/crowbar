use std::ffi::c_void;

pub type Show = extern "C" fn(*mut c_void, *const u8, usize);
