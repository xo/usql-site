---
title: Install usql
description: Install usql from a release, Homebrew, winget, the AUR, apt, dnf, a container or Go.
sidebar:
  order: 1
---

usql is one program, `usql` (`usql.exe` on Windows). Every way to install it below gives you every database driver. Pick the tab for your system.

:::tabs{sync="install"}
::::tab[Release]
1. Download the file for your system from the [releases of usql](https://github.com/xo/usql/releases).
2. Extract `usql` or `usql.exe` from the `.tar.bz2` or `.zip` file.
3. Move the program to a directory in your `PATH` (Linux and macOS) or `%PATH%` (Windows).

The Windows and macOS programs are signed from v0.23.0. Read the [Code signing policy](/project/code-signing-policy/).
::::
::::tab[Homebrew (macOS/Linux)]
Homebrew works on macOS and Linux:

```sh
brew install xo/xo/usql
```

The formula includes the driver for the ODBC databases and needs no option for it. To connect through ODBC, install an ODBC driver manager, such as `unixodbc`, and the ODBC driver of your database.
::::
::::tab[Windows]
The Windows Package Manager does not have usql yet. The package `usql.usql` is planned with v0.23.0, the first release with a signed `usql.exe`. Then this command installs usql:

```powershell
winget install usql.usql
```

Until then, install usql from a release.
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
::::tab[Debian/Ubuntu]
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
::::tab[RHEL/Fedora]
The RPM repository at `rpm.usql.app` has usql for x86_64 and aarch64. It works with dnf and yum on RHEL, CentOS Stream, Rocky Linux, AlmaLinux, Oracle Linux, Fedora and Amazon Linux. The package holds the static program of a release and depends on nothing.

1. Add the repository:

   ```sh
   sudo curl -fsSLo /etc/yum.repos.d/usql.repo https://rpm.usql.app/usql.repo
   ```

2. Install usql:

   ```sh
   sudo dnf install usql
   ```

   dnf asks to import the signing key the first time. Make sure that its fingerprint is `4C6300F4960A98D408109437FB6FCA29DBB4FBA2`, the same key as the apt repository.

On openSUSE, add the repository with `sudo zypper addrepo https://rpm.usql.app/usql.repo`, then run `sudo zypper install usql`.

`sudo dnf upgrade` installs each new release.
::::
::::tab[Docker]
The image `docker.io/usql/usql` works with Docker, Podman and the other container runtimes. This command opens the SQLite file `data/test.db` of the current directory:

```sh
docker run --rm -it --volume "$(pwd)/data:/data" docker.io/usql/usql:latest sqlite3://data/test.db
```
::::
::::tab[Go]
```sh
go install github.com/xo/usql@latest
```
::::
:::

## Make sure that it works

```sh
usql --version
```

usql prints its version. Continue with [First steps](/start/first-steps/).
