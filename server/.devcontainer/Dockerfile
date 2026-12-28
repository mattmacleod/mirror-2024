FROM mcr.microsoft.com/vscode/devcontainers/base:3.0.1-ubuntu26.04

# Install the Go toolchain
COPY --from=golang:1.25-trixie /usr/local/go/ /usr/local/go/
ENV PATH="/usr/local/go/bin:${PATH}"

# Install dev dependencies
#RUN apt update && apt install -y <packages>

# Install pnpm package manager
RUN wget -qO- https://get.pnpm.io/install.sh | ENV="$HOME/.bashrc" SHELL="$(which bash)" bash -

# Mark this folder as safe (we are running as root because of hardware access)
RUN git config --global --add safe.directory /workspaces

# Add the Go bin directories to the PATH
RUN echo 'export PATH="/usr/local/go/bin:/${HOME}/go/bin:${PATH}"' > /etc/profile.d/go-user-bin.sh

# Configure the command history
RUN SNIPPET="export PROMPT_COMMAND='history -a' && export HISTFILE=/commandhistory/.bash_history" \
    && mkdir /commandhistory \
    && touch /commandhistory/.bash_history \
    && chown -R $(whoami): /commandhistory \
    && echo "$SNIPPET" >> "/$(echo $HOME)/.bashrc"
