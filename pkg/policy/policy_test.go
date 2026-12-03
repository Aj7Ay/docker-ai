package policy

import (
	"strings"
	"testing"
)

func argv(s string) []string { return strings.Fields(s) }

func TestClassify(t *testing.T) {
	cases := []struct {
		in   string
		want Risk
	}{
		{"docker ps -a", Safe},
		{"docker logs --tail 20 web", Safe},
		{"docker run -d -p 8080:80 nginx", Safe},
		{"docker run -d -v ./data:/data nginx", Safe},
		{"docker run -d -v data:/data nginx", Safe},
		{"docker scout cves nginx", Safe},
		{"docker compose ps", Safe},
		{"docker rm web", Destructive},
		{"docker rmi nginx", Destructive},
		{"docker kill web", Destructive},
		{"docker stop web", Destructive},
		{"docker container prune -f", Destructive},
		{"docker system prune -a", Destructive},
		{"docker volume rm data", Destructive},
		{"docker network rm net", Destructive},
		{"docker compose down -v", Destructive},
		{"docker buildx prune", Destructive},
		{"docker image remove nginx", Destructive},
		{"docker run --privileged alpine", Dangerous},
		{"docker run -v /:/host alpine", Dangerous},
		{"docker run --volume=/etc:/x alpine", Dangerous},
		{"docker run -v /var/run/docker.sock:/var/run/docker.sock alpine", Dangerous},
		{"docker run --mount type=bind,source=/,target=/h alpine", Dangerous},
		{"docker run --pid=host alpine", Dangerous},
		{"docker run --pid host alpine", Dangerous},
		{"docker run --network=host alpine", Dangerous},
		{"docker run --cap-add SYS_ADMIN alpine", Dangerous},
		{"docker run --security-opt seccomp=unconfined alpine", Dangerous},
		{"docker run --device /dev/sda alpine", Dangerous},
		{"docker -H tcp://10.0.0.5:2375 ps", Dangerous},
		{"docker --context prod rm web", Dangerous},
	}
	for _, c := range cases {
		got := Classify(argv(c.in))
		if got.Risk != c.want {
			t.Errorf("Classify(%q) = %v %v, want %v", c.in, got.Risk, got.Reasons, c.want)
		}
		if got.Risk != Safe && len(got.Reasons) == 0 {
			t.Errorf("Classify(%q): non-safe result needs a reason", c.in)
		}
	}
}
