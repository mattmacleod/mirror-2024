FROM balenalib/raspberrypi3-64-debian:bookworm-run

# Debian removes old Chromium builds from its main repos, which breaks exact pins.
# Install from a dated snapshot instead, which is kept permanently. To upgrade,
# change both values: find the version and its debian-security "first seen" date at
# https://snapshot.debian.org/binary/chromium/
#
# Stay on 145 for the Raspberry Pi 3. Its GPU only supports OpenGL ES 2.0, and
# from 146 Chromium requires ES 3.0 and falls back to software rendering.
ARG CHROMIUM_VERSION=145.0.7632.159-1~deb12u1
ARG CHROMIUM_SNAPSHOT=20260306T064009Z

RUN echo "deb [check-valid-until=no signed-by=/usr/share/keyrings/debian-archive-keyring.gpg] http://snapshot.debian.org/archive/debian-security/${CHROMIUM_SNAPSHOT} bookworm-security main" \
      > /etc/apt/sources.list.d/chromium-snapshot.list \
  && echo 'Acquire::Retries "5";' > /etc/apt/apt.conf.d/80-retries \
  && install_packages \
      "chromium=${CHROMIUM_VERSION}" \
      "chromium-common=${CHROMIUM_VERSION}" \
      libegl1

ENV XDG_RUNTIME_DIR=/run/shm/wayland

# # Install the i3 configuration file and the Chromium launcher.
# COPY src/i3.config /etc/i3/config
# COPY src/chromium.launcher /root

# # Install a policy for Chromium. This will let us limit the capabilities of the
# # browser.
# RUN mkdir -p /etc/chromium/policies/managed
# COPY src/chrome-policy.json /etc/chromium/policies/managed

# Copy the runner script into the container.
COPY src/run.sh /bin

# Run the runner script.
CMD ["/bin/run.sh"]
