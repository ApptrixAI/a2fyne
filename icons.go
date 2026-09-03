package a2fyne

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// iconResource maps an A2UI catalog icon name to a Fyne theme resource. Unknown
// names fall back to a neutral placeholder so rendering never fails.
//
// The theme.*Icon() lookups resolve against the current app's theme, so they
// must not run until an app exists. This is a plain switch (evaluated lazily at
// render time) rather than a package-level map, which would call every
// theme.*Icon() at init — before app.New — and spam "no current app" errors.
func iconResource(name string) fyne.Resource {
	switch name {
	case "accountCircle", "person":
		return theme.AccountIcon()
	case "add":
		return theme.ContentAddIcon()
	case "arrowBack", "rewind":
		return theme.NavigateBackIcon()
	case "arrowForward", "skipNext":
		return theme.NavigateNextIcon()
	case "attachFile":
		return theme.MailAttachmentIcon()
	case "calendarToday", "Event":
		return theme.HistoryIcon()
	case "call", "phone", "send", "mail":
		return theme.MailSendIcon()
	case "camera", "photo":
		return theme.MediaPhotoIcon()
	case "check", "favorite", "star", "starHalf":
		return theme.ConfirmIcon()
	case "close", "favoriteOff", "starOff":
		return theme.CancelIcon()
	case "delete":
		return theme.DeleteIcon()
	case "download":
		return theme.DownloadIcon()
	case "error":
		return theme.ErrorIcon()
	case "fastForward":
		return theme.MediaFastForwardIcon()
	case "folder":
		return theme.FolderIcon()
	case "help":
		return theme.HelpIcon()
	case "home", "locationOn":
		return theme.HomeIcon()
	case "info", "notifications", "notificationsOff":
		return theme.InfoIcon()
	case "lock", "visibilityOff":
		return theme.VisibilityOffIcon()
	case "lockOpen", "visibility":
		return theme.VisibilityIcon()
	case "menu":
		return theme.MenuIcon()
	case "moreVert":
		return theme.MoreVerticalIcon()
	case "moreHoriz":
		return theme.MoreHorizontalIcon()
	case "pause":
		return theme.MediaPauseIcon()
	case "payment", "shoppingCart":
		return theme.DocumentIcon()
	case "play":
		return theme.MediaPlayIcon()
	case "print":
		return theme.DocumentPrintIcon()
	case "refresh":
		return theme.ViewRefreshIcon()
	case "search":
		return theme.SearchIcon()
	case "settings":
		return theme.SettingsIcon()
	case "share":
		return theme.MailForwardIcon()
	case "skipPrevious":
		return theme.MediaSkipPreviousIcon()
	case "stop":
		return theme.MediaStopIcon()
	case "upload":
		return theme.UploadIcon()
	case "volumeDown":
		return theme.VolumeDownIcon()
	case "volumeMute", "volumeOff":
		return theme.VolumeMuteIcon()
	case "volumeUp":
		return theme.VolumeUpIcon()
	case "warning":
		return theme.WarningIcon()
	case "edit":
		return theme.DocumentCreateIcon()
	default:
		return theme.QuestionIcon()
	}
}
