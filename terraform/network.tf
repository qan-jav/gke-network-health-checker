resource "google_compute_network" "main" {
  name                    = "health-checker-vpc"
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "main" {
  name          = "health-checker-subnet"
  ip_cidr_range = "10.10.0.0/24"
  region        = var.region
  network       = google_compute_network.main.id
}

resource "google_compute_firewall" "main" {
  name = "allow-iap-ssh"
  allow {
    protocol = "tcp"
    ports    = ["22"]
  }
  network       = google_compute_network.main.id
  source_ranges = ["35.235.240.0/20"]
}