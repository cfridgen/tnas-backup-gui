package main

import (
	"encoding/json"
	"os"
)

// Config enthält alle gerätespezifischen Einstellungen. Die Vorgaben passen zu einem
// TerraMaster mit TOS 4 (Realtek RTD1296); abweichende Werte in /etc/tnas-backup-gui/config.json.
type Config struct {
	Listen        string `json:"listen"`        // Adresse der Weboberfläche
	DataDir       string `json:"data_dir"`      // Datenvolume (Freigaben nur darunter)
	SnapshotDir   string `json:"snapshot_dir"`  // btrfs-Schnappschüsse des Backups
	BackupDir     string `json:"backup_dir"`    // Ordner, dessen Unterordner geschnappschusst werden
	BackupSource  string `json:"backup_source"` // Anzeigename der Backup-Quelle (z. B. "OMV")
	BackupMaxAgeH int    `json:"backup_max_age_h"`
	StateDir      string `json:"state_dir"`   // eigene Daten (Freigaben-Konfiguration)
	SmbConf       string `json:"smb_conf"`    // erzeugte Samba-Konfiguration
	SmbGlobal     string `json:"smb_global"`  // globale Samba-Einstellungen (Include)
	NetIface      string `json:"net_iface"`   // Netzwerkkarte für Anzeige/Wake-on-LAN
	AdminGroup    string `json:"admin_group"` // nur Mitglieder dürfen sich anmelden
	TosNasDB      string `json:"tos_nasdb"`   // TOS-Datenbank (Passwort-Abgleich für die alte GUI), leer = aus
	SessionHours  int    `json:"session_hours"`
	RcloneBin     string `json:"rclone_bin"`      // rclone für das Cloud-Backup
	CloudMaxHours int    `json:"cloud_max_hours"` // höchstens so lange je nächtlichem Cloud-Lauf
	// zusätzliche Cloud-Quellen außerhalb von backup_dir (Name -> Ordner unter data_dir), z. B.
	// {"Nur-auf-TNAS": "/mnt/md0/Nur-auf-TNAS"} – werden live (ohne Schnappschuss) hochgeladen
	CloudExtraSources map[string]string `json:"cloud_extra_sources"`
	// eigene OAuth-Client-ID für Google Drive (statt der geteilten, oft gedrosselten rclone-ID);
	// config.json dann nur für root lesbar halten
	DriveClientID     string `json:"drive_client_id"`
	DriveClientSecret string `json:"drive_client_secret"`
	// rclone-Bandbreitenplan für Cloud-Uploads (rclone --bwlimit), schützt den Internet-Upload am Tag.
	// Standard: 06:00–01:00 höchstens 1 MByte/s (≈ 8 Mbit/s), nachts unbegrenzt. "off" = nie begrenzen.
	CloudBwLimit string `json:"cloud_bwlimit"`
	// Uhrzeit, zu der der nächtliche Cloud-Lauf spätestens fertig ist (HH:MM, leer = nur cloud_max_hours).
	// Was nicht fertig wird, lädt der nächste Nachtlauf weiter. Standard 06:45 (Leitung tagsüber frei).
	CloudStopAt string `json:"cloud_stop_at"`
}

func defaultConfig() Config {
	return Config{
		Listen:        ":8181",
		DataDir:       "/mnt/md0",
		SnapshotDir:   "/mnt/md0/.snapshots",
		BackupDir:     "/mnt/md0/OMV-Backup",
		BackupSource:  "OMV",
		BackupMaxAgeH: 36,
		StateDir:      "/etc/tnas-backup-gui",
		SmbConf:       "/etc/samba/smb.conf",
		SmbGlobal:     "/etc/samba/smb-extend.conf",
		NetIface:      "eth0",
		AdminGroup:    "admin",
		TosNasDB:      "/etc/base/nasdb",
		SessionHours:  8,
		RcloneBin:     "/opt/tnas-backup-gui/rclone",
		CloudMaxHours: 6,
		CloudStopAt:   "06:45",
	}
}

func loadConfig(path string) (Config, error) {
	c := defaultConfig()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}
