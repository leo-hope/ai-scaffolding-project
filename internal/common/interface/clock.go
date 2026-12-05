// Package commoniface contains shared, technology-neutral interfaces.
package commoniface

import "time"

type Clock interface{ Now() time.Time }
