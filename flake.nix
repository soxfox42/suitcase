{
  inputs = {
    flake-parts.url = "github:hercules-ci/flake-parts";
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    inputs@{ flake-parts, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "aarch64-linux"
        "x86_64-linux"
        "aarch64-darwin"
        "x86_64-darwin"
      ];
      perSystem =
        { pkgs, system, ... }:
        let
          ebitenLibs = with pkgs; [
            libX11
            libXcursor
            libGL
          ];
        in
        {
          devShells.default = pkgs.mkShell (
            {
              packages = with pkgs; [
                go
                gopls
                delve
              ];
            }
            // pkgs.lib.optionalAttrs (pkgs.lib.hasSuffix "-linux" system) {
              shellHook = ''
                export LD_LIBRARY_PATH="${pkgs.lib.makeLibraryPath ebitenLibs}:$LD_LIBRARY_PATH"
              '';
            }
          );

          packages.default = pkgs.buildGoModule {
            pname = "suitcase";
            version = "0.1.0";
            src = ./.;

            vendorHash = "sha256-NnncmhjlPmDrXqVc0Gj4CwqprfQ9/1jdX3GxO7w9CA8=";

            nativeBuildInputs = with pkgs; [ makeWrapper ];

            postFixup = ''
              wrapProgram $out/bin/suitcase \
                --prefix LD_LIBRARY_PATH : "${pkgs.lib.makeLibraryPath ebitenLibs}"
            '';
          };
        };
    };
}
