resource "google_container_cluster" "main" {
  name                     = "health-checker-cluster"
  location                 = var.zone
  network                  = google_compute_network.main.id
  subnetwork               = google_compute_subnetwork.main.id
  remove_default_node_pool = true
  initial_node_count       = 1
  deletion_protection      = false

  ip_allocation_policy {}
}

resource "google_container_node_pool" "primary_nodes" {
  name       = "health-checker-pool"
  location   = var.zone
  cluster    = google_container_cluster.main.id
  node_count = 1

  node_config {
    machine_type = "e2-medium"
    disk_size_gb = 20
    disk_type    = "pd-standard"
  }
}