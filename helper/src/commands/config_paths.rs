//! Closed allow-list of on-disk config targets the helper is permitted to
//! write. The enum is the only way a caller can address a file — string paths
//! never cross the socket boundary — so adding a new writable target requires
//! a code change here and is visible in review.

use std::path::{Path, PathBuf};

use thiserror::Error;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ConfigPath {
    MMDVMHost,
    DMRGateway,
    YSFGateway,
    P25Gateway,
    NXDNGateway,
    DGIdGateway,
    DAPNETGateway,
    APRSGateway,
    M17Gateway,
    YSF2DMR,
    DMR2YSF,
    YSF2NXDN,
    YSF2P25,
    DMR2NXDN,
    NXDN2DMR,
    IRCDDBGateway,
    DStarRepeater,
    StarNetServer,
    TimeServer,
    PiStarRemote,
}

#[derive(Debug, Error)]
pub enum ConfigPathError {
    #[error("unknown config target: {0}")]
    Unknown(String),
}

impl ConfigPath {
    pub fn from_name(s: &str) -> Result<Self, ConfigPathError> {
        let key = s.to_ascii_lowercase();
        match key.as_str() {
            "mmdvmhost" => Ok(Self::MMDVMHost),
            "dmrgateway" => Ok(Self::DMRGateway),
            "ysfgateway" => Ok(Self::YSFGateway),
            "p25gateway" => Ok(Self::P25Gateway),
            "nxdngateway" => Ok(Self::NXDNGateway),
            "dgidgateway" => Ok(Self::DGIdGateway),
            "dapnetgateway" => Ok(Self::DAPNETGateway),
            "aprsgateway" => Ok(Self::APRSGateway),
            "m17gateway" => Ok(Self::M17Gateway),
            "ysf2dmr" => Ok(Self::YSF2DMR),
            "dmr2ysf" => Ok(Self::DMR2YSF),
            "ysf2nxdn" => Ok(Self::YSF2NXDN),
            "ysf2p25" => Ok(Self::YSF2P25),
            "dmr2nxdn" => Ok(Self::DMR2NXDN),
            "nxdn2dmr" => Ok(Self::NXDN2DMR),
            "ircddbgateway" => Ok(Self::IRCDDBGateway),
            "dstarrepeater" => Ok(Self::DStarRepeater),
            "starnetserver" => Ok(Self::StarNetServer),
            "timeserver" => Ok(Self::TimeServer),
            "pistar-remote" | "pistarremote" => Ok(Self::PiStarRemote),
            _ => Err(ConfigPathError::Unknown(s.to_string())),
        }
    }

    /// Canonical daemon short-name used in audit logs and `systemctl` unit ids.
    pub fn as_name(&self) -> &'static str {
        match self {
            Self::MMDVMHost => "mmdvmhost",
            Self::DMRGateway => "dmrgateway",
            Self::YSFGateway => "ysfgateway",
            Self::P25Gateway => "p25gateway",
            Self::NXDNGateway => "nxdngateway",
            Self::DGIdGateway => "dgidgateway",
            Self::DAPNETGateway => "dapnetgateway",
            Self::APRSGateway => "aprsgateway",
            Self::M17Gateway => "m17gateway",
            Self::YSF2DMR => "ysf2dmr",
            Self::DMR2YSF => "dmr2ysf",
            Self::YSF2NXDN => "ysf2nxdn",
            Self::YSF2P25 => "ysf2p25",
            Self::DMR2NXDN => "dmr2nxdn",
            Self::NXDN2DMR => "nxdn2dmr",
            Self::IRCDDBGateway => "ircddbgateway",
            Self::DStarRepeater => "dstarrepeater",
            Self::StarNetServer => "starnetserver",
            Self::TimeServer => "timeserver",
            Self::PiStarRemote => "pistar-remote",
        }
    }

    pub fn path(&self) -> &'static Path {
        Path::new(match self {
            Self::MMDVMHost => "/etc/mmdvmhost",
            Self::DMRGateway => "/etc/dmrgateway",
            Self::YSFGateway => "/etc/ysfgateway",
            Self::P25Gateway => "/etc/p25gateway",
            Self::NXDNGateway => "/etc/nxdngateway",
            Self::DGIdGateway => "/etc/dgidgateway",
            Self::DAPNETGateway => "/etc/dapnet",
            Self::APRSGateway => "/etc/aprsgateway",
            Self::M17Gateway => "/etc/m17gateway",
            Self::YSF2DMR => "/etc/ysf2dmr",
            Self::DMR2YSF => "/etc/dmr2ysf",
            Self::YSF2NXDN => "/etc/ysf2nxdn",
            Self::YSF2P25 => "/etc/ysf2p25",
            Self::DMR2NXDN => "/etc/dmr2nxdn",
            Self::NXDN2DMR => "/etc/nxdn2dmr",
            Self::IRCDDBGateway => "/etc/ircddbgateway",
            Self::DStarRepeater => "/etc/dstarrepeater",
            Self::StarNetServer => "/etc/starnetserver",
            Self::TimeServer => "/etc/timeserver",
            Self::PiStarRemote => "/etc/pistar-remote",
        })
    }

    /// Resolve the concrete on-disk target, taking any test-time root override
    /// into account. Production callers should always pass `None`.
    pub fn resolved_path(&self, root_override: Option<&Path>) -> PathBuf {
        match root_override {
            None => self.path().to_path_buf(),
            Some(root) => root.join(self.as_name()),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn known_names_resolve() {
        assert_eq!(ConfigPath::from_name("mmdvmhost").unwrap(), ConfigPath::MMDVMHost);
        assert_eq!(ConfigPath::from_name("MMDVMHost").unwrap(), ConfigPath::MMDVMHost);
        assert_eq!(ConfigPath::from_name("dapnetgateway").unwrap().path(), Path::new("/etc/dapnet"));
        assert_eq!(ConfigPath::from_name("pistar-remote").unwrap(), ConfigPath::PiStarRemote);
    }

    #[test]
    fn unknown_name_rejected() {
        assert!(ConfigPath::from_name("rm-rf").is_err());
        assert!(ConfigPath::from_name("").is_err());
    }
}
