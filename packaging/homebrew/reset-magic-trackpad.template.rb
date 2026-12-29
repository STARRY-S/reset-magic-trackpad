# Homebrew Formula template for STARRY-S/homebrew-tap.
#
# Render and copy to your tap repository as `Formula/reset-magic-trackpad.rb`:
#   VERSION="v0.1.0"
#   SHA256="$(curl -sL "https://github.com/STARRY-S/reset-magic-trackpad/archive/refs/tags/${VERSION}.tar.gz" | shasum -a 256 | awk '{print $1}')"
#   sed -e "s/{{VERSION}}/${VERSION}/g" -e "s/{{SHA256}}/${SHA256}/g" \
#     packaging/homebrew/reset-magic-trackpad.template.rb > Formula/reset-magic-trackpad.rb
class ResetMagicTrackpad < Formula
  desc "Reset Apple Magic Trackpad USB & Bluetooth connections on macOS to fix input lag"
  homepage "https://github.com/STARRY-S/reset-magic-trackpad"
  url "https://github.com/STARRY-S/reset-magic-trackpad/archive/refs/tags/{{VERSION}}.tar.gz"
  sha256 "{{SHA256}}"
  license "MIT"

  depends_on :macos
  depends_on "go" => :build
  depends_on "pkgconf" => :build
  depends_on "libusb"
  depends_on "blueutil" => :recommended

  def install
    ldflags = %W[
      -X github.com/STARRY-S/reset-magic-trackpad/pkg/version.Version=v#{version}
      -X github.com/STARRY-S/reset-magic-trackpad/pkg/version.Commit=homebrew
      -X github.com/STARRY-S/reset-magic-trackpad/pkg/version.Date=#{time.utc.iso8601}
    ]
    system "go", "build", *std_go_args(ldflags: ldflags), "."
  end

  service do
    run [
      opt_bin/"reset-magic-trackpad",
      "-mode", "usb",
      "-min-interval", "1h",
      "-reset-on-wake",
      "-wait-idle", "5s",
      "-idle-timeout", "10m",
      "-ignore-not-found",
    ]
    run_type :interval
    interval 60
    process_type :background
    log_path var/"log/reset-magic-trackpad.log"
    error_log_path var/"log/reset-magic-trackpad.log"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/reset-magic-trackpad -version")
  end
end
