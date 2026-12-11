package browser

import (
	"regexp"
	"strings"

	"github.com/soundrussian/browser/v2/matchers"
	"github.com/soundrussian/browser/v2/platforms"
	"github.com/soundrussian/browser/v2/utils"
)

// PlatformMatcher is an interface for user agent platform matchers.
// A platform matcher is used to detect the platform from the user agent string.
type PlatformMatcher interface {
	Matcher
	Version() string // Version returns the version of the platforms.
}

// Platform is a struct that contains information about the user agent's platforms.
type Platform struct {
	userAgent  string          // the user agent string
	matcher    PlatformMatcher // detected platform matcher
	registered bool            // indicates if the platform matcher has been registered
}

// NewPlatform creates a new platform based on the user agent string.
//
// UserAgentSizeError is returned if the user agent string is larger than the limit.
func NewPlatform(userAgent string) (*Platform, error) {
	// if user agent is larger than the limit, return error
	if len(userAgent) > userAgentSizeLimit {
		return nil, ErrUserAgentSizeExceeded
	}

	p := &Platform{
		userAgent: userAgent,
	}
	p.register()

	return p, nil
}

// register registers the platform matcher detected from the user agent string.
func (p *Platform) register() {
	parser := platforms.NewUAParser(p.userAgent)
	// define all your platform matchers here
	// the order of the matchers is important as some user agents may contain multiple platform keywords
	matchers := []PlatformMatcher{
		platforms.NewAdobeAir(parser),
		platforms.NewBlackBerry(parser),
		platforms.NewKaiOS(parser),
		platforms.NewWindowsPhone(parser), // Should come before iOS because of window-phone-2 example
		platforms.NewIOS(parser),
		platforms.NewMac(parser),
		platforms.NewWatchOS(parser),
		platforms.NewWindowsMobile(parser),
		platforms.NewXbox(parser), // Should come before Windows
		platforms.NewWindows(parser),
		platforms.NewKindle(parser), // Should come before Android
		platforms.NewWebOS(parser),  // Should come before Android
		platforms.NewAndroid(parser),
		platforms.NewLinux(parser),
		platforms.NewFirefoxOS(parser),
		platforms.NewChromeOS(parser),
		platforms.NewNintendo(parser),
		platforms.NewPlaystation(parser),
		platforms.NewUnknown(parser),
	}

	for _, matcher := range matchers {
		if matcher.Match() {
			p.matcher = matcher
			break
		}
	}

	p.registered = true
}

// getMatcher returns the platform matcher detected from the user agent string.
// If the platform matcher has not been registered, it will be registered.
func (p *Platform) getMatcher() PlatformMatcher {
	if !p.registered {
		p.register()
	}

	return p.matcher
}

// Name returns the name of the platform.
func (p *Platform) Name() string {
	return p.getMatcher().Name()
}

var safariVersionToken = regexp.MustCompile(`\bVersion/(\d+(?:\.\d+)*)(?:\s|$)`)

// Version returns the version of the platform. For iOS Safari with a frozen OS
// token, it estimates the iOS version from the Safari version.
// See https://webkit.org/blog/17333/webkit-features-in-safari-26-0/.
func (p *Platform) Version() string {
	matcher := p.getMatcher()
	version := matcher.Version()
	if _, ok := matcher.(*platforms.IOS); !ok || (version != "18.6" && version != "18.6.2") {
		return version
	}

	token := safariVersionToken.FindStringSubmatch(p.userAgent)
	if len(token) != 0 && utils.VersionGTE(token[1], "26") {
		browser := Browser{userAgent: p.userAgent}
		if _, ok := browser.getMatcher().(*matchers.Safari); ok {
			return token[1]
		}
	}
	return version
}

// IsAdobeAir returns true if the user agent string matches Adobe AIR.
func (p *Platform) IsAdobeAir() bool {
	if _, ok := p.getMatcher().(*platforms.AdobeAir); ok {
		return true
	}

	return false
}

func (p *Platform) IsAdobeAirVersionCompatible(version string) bool {
	actualVersion := p.getMatcher().Version()
	return p.IsAdobeAir() && utils.VersionGTE(actualVersion, version)
}

// IsAndroid returns true if the user agent string matches Android.
func (p *Platform) IsAndroid() bool {
	if _, ok := p.getMatcher().(*platforms.Android); ok {
		return true
	}

	return false
}

// IsChromeOS returns true if the user agent string matches Chrome OS.
func (p *Platform) IsChromeOS() bool {
	if _, ok := p.getMatcher().(*platforms.ChromeOS); ok {
		return true
	}

	return false
}

// IsChromeOSVersionCompatible returns true if the user agent string matches Chrome OS and
// the version is greater than or equal to the specified version.
func (p *Platform) IsChromeOSVersionCompatible(version string) bool {
	return p.IsChromeOS() &&
		utils.VersionGTE(p.getMatcher().Version(), version)
}

// IsIOS returns true if the user agent string matches iOS.
func (p *Platform) IsIOS() bool {
	if _, ok := p.getMatcher().(*platforms.IOS); ok {
		return true
	}

	return false
}

// IsWatchOS returns true if the user agent string matches Watch OS.
func (p *Platform) IsWatchOS() bool {
	if _, ok := p.getMatcher().(*platforms.WatchOS); ok {
		return true
	}

	return false
}

// IsKaiOS returns true if the user agent string matches KaiOS.
func (p *Platform) IsKaiOS() bool {
	if _, ok := p.getMatcher().(*platforms.KaiOS); ok {
		return true
	}

	return false
}

// IsKindle returns true if the user agent string matches Kindle.
func (p *Platform) IsKindle() bool {
	if _, ok := p.getMatcher().(*platforms.Kindle); ok {
		return true
	}

	return false
}

// IsLinux returns true if the platform is Linux.
func (p *Platform) IsLinux() bool {
	if _, ok := p.getMatcher().(*platforms.Linux); ok {
		return true
	}

	return false
}

// IsBlackBerry returns true if platform is BlackBerry.
func (p *Platform) IsBlackBerry() bool {
	if _, ok := p.getMatcher().(*platforms.BlackBerry); ok {
		return true
	}

	return false
}

// IsLinux returns true if the platform is Nintendo.
func (p *Platform) IsNintendo() bool {
	if _, ok := p.getMatcher().(*platforms.Nintendo); ok {
		return true
	}

	return false
}

// IsPlaystation returns true if platform is PlayStation
func (p *Platform) IsPlaystation() bool {
	if _, ok := p.getMatcher().(*platforms.Playstation); ok {
		return true
	}

	return false
}

// IsWindowsMobile returns true if the platform is Windows Mobile.
func (p *Platform) IsWindowsMobile() bool {
	if _, ok := p.getMatcher().(*platforms.WindowsMobile); ok {
		return true
	}

	return false
}

// IsWindowsPhone returns true if the platform is Windows Phone.
func (p *Platform) IsWindowsPhone() bool {
	if _, ok := p.getMatcher().(*platforms.WindowsPhone); ok {
		return true
	}

	return false
}

// IsIOSApp returns true if the platform is iOS app and the user agent string does not contain Safari.
func (p *Platform) IsIOSApp() bool {
	if p.IsIOS() && !strings.Contains(p.userAgent, "Safari") {
		return true
	}
	return false
}

// IsIOSWebview is an alias for IsIOSApp.
func (p *Platform) IsIOSWebview() bool {
	return p.IsIOSApp()
}

var androidRgCompiled = regexp.MustCompile(`\bwv\b`)

// IsAndroidApp returns true if the platform is Android app and the user agent string contains wv.
// https://developer.chrome.com/docs/multidevice/user-agent/#webview_user_agent
func (p *Platform) IsAndroidApp() bool {
	if p.IsAndroid() && androidRgCompiled.MatchString(p.userAgent) {
		return true
	}
	return false
}

// IsAndroidWebview is an alias for IsAndroidApp.
func (p *Platform) IsAndroidWebview() bool {
	return p.IsAndroidApp()
}

// IsWindows returns true if the platform is Windows.
func (p *Platform) IsWindows() bool {
	if _, ok := p.getMatcher().(*platforms.Windows); ok {
		return true
	}

	return false
}

var xpVersionRgCompiled = regexp.MustCompile(`5\.[12]`)

// IsWindowsXP returns true if the platform is Windows XP.
func (p *Platform) IsWindowsXP() bool {
	v := p.getMatcher().Version()

	if p.IsWindows() && xpVersionRgCompiled.MatchString(v) {
		return true
	}

	return false
}

// IsWindowsVista returns true if the platform is Windows Vista.
func (p *Platform) IsWindowsVista() bool {
	v := p.getMatcher().Version()
	if p.IsWindows() && v == "6.0" {
		return true
	}
	return false
}

// IsWindows7 returns true if the platform is Windows 7.
func (p *Platform) IsWindows7() bool {
	ver := p.getMatcher().Version()
	if p.IsWindows() && ver == "6.1" {
		return true
	}
	return false
}

var window8VersionRgCompiled = regexp.MustCompile(`6\.[2-3]`)

// IsWindows8 returns true if the platform is Windows 8.
func (p *Platform) IsWindows8() bool {
	ver := p.getMatcher().Version()
	if p.IsWindows() && window8VersionRgCompiled.MatchString(ver) {
		return true
	}
	return false
}

// IsWindows8_1 returns true if the platform is Windows 8.1.
func (p *Platform) IsWindows8_1() bool {
	ver := p.getMatcher().Version()
	if p.IsWindows() && ver == "6.3" {
		return true
	}
	return false
}

// IsWindows10 returns true if the platform is Windows 10.
func (p *Platform) IsWindows10() bool {
	ver := p.getMatcher().Version()
	if p.IsWindows() && ver == "10.0" {
		return true
	}
	return false
}

// IsWindowsRT returns true if the platform is Windows RT.
func (p *Platform) IsWindowsRT() bool {
	if p.IsWindows8() && strings.Contains(p.userAgent, "ARM") {
		return true
	}
	return false
}

var windowsx64rgCompiled = regexp.MustCompile(`(Win64|x64|Windows NT 5\.2)`)

// IsWindowsX64 returns true if the platform is Windows x64.
func (p *Platform) IsWindowsX64() bool {
	if p.IsWindows() && windowsx64rgCompiled.MatchString(p.userAgent) {
		return true
	}
	return false
}

var windowsWOW64rgCompiled = regexp.MustCompile(`(?i)WOW64`)

func (p *Platform) IsWindowsWOW64() bool {
	if p.IsWindows() && windowsWOW64rgCompiled.MatchString(p.userAgent) {
		return true
	}
	return false
}

func (p *Platform) IsWindowsX64Inclusive() bool {
	return p.IsWindowsX64() || p.IsWindowsWOW64()
}

// IsWindowsTouchScreenDesktop returns true if the platform is Windows 8 and the user agent string contains Touch.
func (p *Platform) IsWindowsTouchScreenDesktop() bool {
	if p.IsWindows() && strings.Contains(p.userAgent, "Touch") {
		return true
	}
	return false
}

// IsXbox returns true if the platform is Xbox.
func (p *Platform) IsXbox() bool {
	if _, ok := p.getMatcher().(*platforms.Xbox); ok {
		return true
	}

	return false
}

// IsXbox returns true if the platform is WebOS.
func (p *Platform) IsWebOS() bool {
	if _, ok := p.getMatcher().(*platforms.WebOS); ok {
		return true
	}

	return false
}

// IsMac returns true if the platform is MacOS
func (p *Platform) IsMac() bool {
	if _, ok := p.getMatcher().(*platforms.Mac); ok {
		return true
	}

	return false
}
