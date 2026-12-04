{
  description = "Ferramentas de build e catálogo Nix do Melkor";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";

  outputs = { nixpkgs, ... }:
    let
      system = "x86_64-linux";
      pkgs = nixpkgs.legacyPackages.${system};
      runtime = pkgs.nix;
      closure = pkgs.closureInfo { rootPaths = [ runtime ]; };
    in {
      packages.${system} = {
        inherit (pkgs) nushell;
        firefox = pkgs.firefox-esr.override {
          extraPolicies.DNSOverHTTPS = {
            Enabled = false;
            Locked = true;
          };
        };

        nix-runtime = pkgs.runCommand "melkor-nix-runtime-${runtime.version}" { } ''
          mkdir -p "$out/store"
          while IFS= read -r path; do
            cp -a -- "$path" "$out/store/"
          done < ${closure}/store-paths
          cp ${closure}/registration "$out/registration"
          cp ${closure}/store-paths "$out/store-paths"
          printf '%s\n' '${runtime}' > "$out/runtime-path"
        '';
      };

      devShells.${system}.buildroot = pkgs.mkShell {
        packages = with pkgs; [
          bash bc binutils bison bzip2 coreutils cpio curl diffutils dosfstools e2fsprogs
          file findutils flex gawk git gnugrep gnumake gnused gnutar gzip m4 mtools
          patch perl pkg-config python3 rsync texinfo unzip util-linux wget which xz
        ];
        buildInputs = with pkgs; [ elfutils ncurses openssl zlib ];
        SSL_CERT_FILE = "${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt";
        CURL_CA_BUNDLE = "${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt";
      };
    };
}
