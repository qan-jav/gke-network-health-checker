## kubectl: how to check each part

### Deployment / Pods (is my app running?)
kubectl get pods                          # status: Running? READY 1/1?
kubectl get pods -w                       # watch live (Ctrl+C to stop)
kubectl describe pod <name> | tail -10    # Events at the bottom = WHY it fails
kubectl logs deploy/<name> --tail=20      # what the app prints

### Service (can traffic reach my pods?)
kubectl get svc                           # does the Service exist, which port?
kubectl get endpoints <service-name>      # pod IPs behind the Service
                                          # EMPTY = selector doesn't match pod labels!

### Test from my laptop
kubectl port-forward svc/<name> 8080:8080
curl -s localhost:8080/healthz

### Common errors I've seen
| Error | Meaning | Fix |
|---|---|---|
| ErrImagePull / ImagePullBackOff | can't download image | k3d image import + imagePullPolicy: IfNotPresent |
| CreateContainerConfigError | config problem, read describe | e.g. add runAsUser: 65532 |
| endpoints empty | Service can't find pods | selector must match pod labels exactly |