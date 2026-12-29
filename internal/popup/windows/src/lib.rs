use serde::Deserialize;
use std::panic::{catch_unwind, AssertUnwindSafe};
#[cfg(windows)]
use std::{ffi::CStr, os::raw::c_char};

#[cfg(windows)]
mod ui;

const FFI_OK: i32 = 0;
const FFI_INVALID_REQUEST: i32 = 2;
const FFI_PANIC: i32 = 3;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct PopupChoice {
    id: String,
    name: String,
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct PopupRequest {
    file: String,
    category: String,
    event: String,
    callback: String,
    token: String,
    duration: u64,
    position: String,
    #[serde(rename = "dragEnabled")]
    drag_enabled: bool,
    choices: Vec<PopupChoice>,
    #[serde(rename = "openFile")]
    open_file: bool,
    #[serde(rename = "openLocation")]
    open_location: bool,
    confirm: bool,
}

fn parse_popup_payload(payload: &str) -> Result<PopupRequest, String> {
    let request: PopupRequest =
        serde_json::from_str(payload).map_err(|_| "invalid popup payload".to_string())?;
    if !std::path::Path::new(&request.file).is_absolute()
        || request.category.is_empty()
        || request.event.is_empty()
    {
        return Err("popup requires an absolute file path, category, and event".to_string());
    }
    if request.token.is_empty() {
        return Err("popup authentication token is required".to_string());
    }
    let Some((host, port)) = request.callback.split_once(':') else {
        return Err("popup callback must use an IPv4 loopback endpoint".to_string());
    };
    if host != "127.0.0.1" || port.parse::<u16>().map_or(true, |port| port == 0) {
        return Err("popup callback must use an IPv4 loopback endpoint".to_string());
    }
    if !(1..=3600).contains(&request.duration) {
        return Err("popup duration must be between 1 and 3600 seconds".to_string());
    }
    if request.position != "bottom_right" {
        return Err("unsupported popup position".to_string());
    }
    if request.choices.is_empty()
        || request
            .choices
            .iter()
            .any(|choice| choice.id.is_empty() || choice.name.is_empty())
    {
        return Err("popup requires valid destination choices".to_string());
    }
    Ok(request)
}

fn ffi_status<F>(run: F) -> i32
where
    F: FnOnce() -> Result<(), String>,
{
    match catch_unwind(AssertUnwindSafe(run)) {
        Ok(Ok(())) => FFI_OK,
        Ok(Err(error)) => {
            eprintln!("[popup] {error}");
            FFI_INVALID_REQUEST
        }
        Err(_) => {
            eprintln!("[popup] Rust popup panicked");
            FFI_PANIC
        }
    }
}

#[cfg(windows)]
#[no_mangle]
/// Runs one popup request in the calling process.
///
/// # Safety
/// `payload` must be null or point to a NUL-terminated UTF-8 string that stays
/// valid for the duration of this call.
pub unsafe extern "C" fn organizer_run_popup(payload: *const c_char) -> i32 {
    ffi_status(|| {
        if payload.is_null() {
            return Err("popup payload pointer is null".to_string());
        }
        let payload = unsafe { CStr::from_ptr(payload) }
            .to_str()
            .map_err(|_| "popup payload is not valid UTF-8".to_string())?;
        let request = parse_popup_payload(payload)?;
        ui::run(request)
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    const VALID: &str = r#"{
        "file":"C:\\Downloads\\日本語 file.zip",
        "category":"Compacted",
        "event":"event-1",
        "callback":"127.0.0.1:45219",
        "token":"0123456789abcdef",
        "duration":15,
        "position":"bottom_right",
        "dragEnabled":true,
        "choices":[{"id":"current","name":"Downloads"}],
        "openFile":true,
        "openLocation":false,
        "confirm":true
    }"#;

    #[test]
    fn parses_unicode_file_and_preserves_action_flags() {
        let request = parse_popup_payload(VALID).expect("valid popup payload");
        assert_eq!(request.file, r"C:\Downloads\日本語 file.zip");
        assert_eq!(request.category, "Compacted");
        assert!(request.drag_enabled);
        assert!(request.open_file);
        assert!(!request.open_location);
        assert!(request.confirm);
    }

    #[test]
    fn rejects_non_loopback_callback() {
        let payload = VALID.replace("127.0.0.1:45219", "192.168.1.8:45219");
        assert!(parse_popup_payload(&payload).is_err());
    }

    #[test]
    fn rejects_relative_file_path() {
        let payload = VALID.replace(
            r#""file":"C:\\Downloads\\日本語 file.zip""#,
            r#""file":"relative.zip""#,
        );
        assert!(parse_popup_payload(&payload).is_err());
    }

    #[test]
    fn rejects_invalid_duration_or_missing_choices() {
        let invalid_duration = VALID.replace("\"duration\":15", "\"duration\":0");
        let empty_choices = VALID.replace("[{\"id\":\"current\",\"name\":\"Downloads\"}]", "[]");
        assert!(parse_popup_payload(&invalid_duration).is_err());
        assert!(parse_popup_payload(&empty_choices).is_err());
    }

    #[test]
    fn contains_panics_at_the_ffi_boundary() {
        assert_eq!(ffi_status(|| panic!("test panic")), FFI_PANIC);
    }
}
