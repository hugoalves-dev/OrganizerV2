use std::ffi::c_int;

const SUCCESS: c_int = 0;
const PANIC: c_int = 1;
#[cfg(windows)]
const OLE_FAILURE: c_int = 2;

#[cfg(windows)]
#[link(name = "ole32")]
extern "system" {
    fn OleInitialize(reserved: *mut std::ffi::c_void) -> i32;
    fn OleUninitialize();
}

#[cfg(windows)]
fn check_ole() -> c_int {
    // Every successful call, including S_FALSE, requires a matching
    // OleUninitialize on the same thread.
    unsafe {
        if OleInitialize(std::ptr::null_mut()) < 0 {
            return OLE_FAILURE;
        }
        OleUninitialize();
    }
    SUCCESS
}

#[cfg(not(windows))]
fn check_ole() -> c_int {
    // Allows the C ABI and process lifecycle to be exercised on Linux.
    SUCCESS
}

#[no_mangle]
pub extern "C" fn organizer_popup_probe(force_panic: c_int) -> c_int {
    // Only integers cross the ABI. Rust retains ownership of the panic payload.
    std::panic::catch_unwind(|| {
        assert_eq!(force_panic, 0, "intentional probe panic");
        check_ole()
    })
    .unwrap_or(PANIC)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn returns_success() {
        assert_eq!(organizer_popup_probe(0), SUCCESS);
    }

    #[test]
    fn contains_panic_at_ffi_boundary() {
        assert_eq!(organizer_popup_probe(1), PANIC);
    }
}

#[cfg(windows)]
#[link(name = "kernel32")]
extern "system" {
    fn GetConsoleCP() -> u32;
}

#[no_mangle]
pub extern "C" fn organizer_popup_has_console() -> c_int {
    #[cfg(windows)]
    {
        c_int::from(unsafe { GetConsoleCP() } != 0)
    }
    #[cfg(not(windows))]
    {
        0
    }
}
