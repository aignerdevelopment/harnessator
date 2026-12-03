# typed: false
# frozen_string_literal: true

# Harnessator homebrew tap formula. The GitHub repository doubles as the
# tap: `brew install aignerdevelopment/harnessator/harnessator`.
# version and sha256 lines are auto-bumped by the release pipeline
# (scripts/bump-packages.sh) from the release's checksums file - do not
# hand-edit them; the `# bump:` markers are the machine anchors.

class Harnessator < Formula
  desc "Package manager and policy layer for AI coding-harness configuration"
  homepage "https://github.com/aignerdevelopment/harnessator"
  version "1.1.2" # bump:version
  license "Apache-2.0"

  on_macos do
    on_arm do
      url "https://github.com/aignerdevelopment/harnessator/releases/download/v#{version}/harnessator_v#{version}_darwin_arm64.tar.gz"
      sha256 "b5320cfc670bf60e6c66a8b1fb98853afd1e2a12aee125f3b9c8cd9ecbaff712" # bump:sha:darwin_arm64
    end
    on_intel do
      url "https://github.com/aignerdevelopment/harnessator/releases/download/v#{version}/harnessator_v#{version}_darwin_amd64.tar.gz"
      sha256 "8924acf2f20fca74a4498a89f02f2d52dc2f56d2b255783a67bdbf179ca5281d" # bump:sha:darwin_amd64
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/aignerdevelopment/harnessator/releases/download/v#{version}/harnessator_v#{version}_linux_arm64.tar.gz"
      sha256 "28cafad3888e0dde93ee1c2f21e7b4890c67f844bd69c2b9e7bd6f02fc895693" # bump:sha:linux_arm64
    end
    on_intel do
      url "https://github.com/aignerdevelopment/harnessator/releases/download/v#{version}/harnessator_v#{version}_linux_amd64.tar.gz"
      sha256 "1a9c0a711c04431df23c846448a6e29a52871e493d140a1c3f73bcf5914ca84d" # bump:sha:linux_amd64
    end
  end

  # native windows: irm https://raw.githubusercontent.com/aignerdevelopment/harnessator/main/install.ps1 | iex

  def install
    binary = Dir.children(buildpath)
                .grep(/\Aharnessator_/)
                .map { |name| buildpath/name }
                .find { |path| path.file? && path.executable? }
    odie "harnessator binary not found in the release archive" if binary.nil?
    bin.install binary => "harnessator"
    license_file = Dir.children(buildpath).find { |name| name.casecmp("LICENSE").zero? }
    prefix.install buildpath/license_file if license_file
  end

  test do
    # the release binary embeds its version; the install is proven by
    # the CLI answering with the tool's own contract surface
    assert_match version.to_s, shell_output("#{bin}/harnessator version")
  end
end
