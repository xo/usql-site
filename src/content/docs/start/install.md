---
title: Install usql
description: Install usql from a release, with apt, Homebrew, the AUR, Go or a container.
sidebar:
  order: 1
---

usql is one program, `usql` (`usql.exe` on Windows). Every way to install it below gives you every database driver. Pick the tab for your system.

:::tabs{sync="install"}
::::tab[Release]
1. Download the file for your system from the [releases of usql](https://github.com/xo/usql/releases).
2. Extract `usql` or `usql.exe` from the `.tar.bz2` or `.zip` file.
3. Move the program to a directory in your `PATH` (Linux and macOS) or `%PATH%` (Windows).
::::
::::tab[Debian and Ubuntu]
The apt repository at `apt.usql.app` has usql for amd64 and arm64. The package holds the static program of a release and depends on nothing, so it installs on every release of Debian and Ubuntu.

1. Add the signing key and the repository:

   ```sh
   sudo install -d -m 0755 /etc/apt/keyrings
   sudo curl -fsSLo /etc/apt/keyrings/usql.gpg https://apt.usql.app/usql.gpg
   echo 'deb [signed-by=/etc/apt/keyrings/usql.gpg] https://apt.usql.app stable main' \
     | sudo tee /etc/apt/sources.list.d/usql.list
   ```

2. Make sure that the key is the key of usql. Its fingerprint is `4C6300F4960A98D408109437FB6FCA29DBB4FBA2`:

   ```sh
   gpg --show-keys /etc/apt/keyrings/usql.gpg
   ```

3. Install usql:

   ```sh
   sudo apt update
   sudo apt install usql
   ```

`sudo apt upgrade` installs each new release.
::::
::::tab[Homebrew]
Homebrew works on macOS and Linux:

```sh
brew install xo/xo/usql
```

For the ODBC databases, add the tap and install with ODBC:

```sh
brew tap xo/xo
brew install --with-odbc usql
```
::::
::::tab[Arch Linux]
On Arch Linux, install usql from the AUR. `usql-bin` installs the released program:

```sh
yay -S usql-bin
```

`usql` builds it from source, which takes much longer because it compiles every driver:

```sh
yay -S usql
```
::::
::::tab[Go]
```sh
go install github.com/xo/usql@latest
```
::::
::::tab[Container]
The image `docker.io/usql/usql` works with Docker, Podman and the other container runtimes. This command opens the SQLite file `data/test.db` of the current directory:

```sh
docker run --rm -it --volume "$(pwd)/data:/data" docker.io/usql/usql:latest sqlite3://data/test.db
```
::::
:::

## Make sure that it works

```sh
usql --version
```

usql prints its version. Continue with [First steps](/start/first-steps/).
