output "cluster_name" {
  value = google_container_cluster.main.name
}

output "cluster_zone" {
  value = google_container_cluster.main.location
}