package api

import (
	"net/http"
	"strconv"
	"strings"
	"sync"

	"teachain/internal/db"
	"teachain/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	qrcode "github.com/skip2/go-qrcode"
)

type Server struct {
	Svc      *service.Service
	sessions map[string]uint
	mu       sync.Mutex
}

func NewRouter(svc *service.Service, webDir string) *gin.Engine {
	s := &Server{Svc: svc, sessions: map[string]uint{}}
	r := gin.Default()

	r.Static("/static", webDir)
	r.GET("/", func(c *gin.Context) { c.File(webDir + "/index.html") })
	r.GET("/trace/:token", func(c *gin.Context) { c.File(webDir + "/trace.html") })

	r.POST("/api/login", s.login)
	r.POST("/api/register", s.register)
	r.GET("/api/me", s.auth(), s.me)
	r.GET("/api/dashboard", s.auth(), s.dashboard)
	r.GET("/api/chain", s.chainInfo)

	api := r.Group("/api")
	{
		api.POST("/lands", s.auth("farmer"), s.submitLand)
		api.GET("/lands", s.auth(), s.listLands)
		api.POST("/lands/:id/audit", s.auth(), s.auditLand)
		api.POST("/batches", s.auth("farmer"), s.createBatch)
		api.GET("/batches", s.auth(), s.listBatches)
		api.POST("/trace/:batchId/:stage", s.auth(), s.saveTrace)
		api.POST("/chain/upload", s.auth("farmer", "processor", "logistics"), s.uploadChain)
		api.GET("/verify/:batchId", s.auth(), s.verify)
		api.GET("/qr/:batchId", s.auth(), s.qrCode)
		api.GET("/batches/:batchId/stages", s.auth(), s.batchStages)
		api.GET("/stats", s.auth(), s.stats)
		api.GET("/admin/users", s.auth(), s.adminUsers)
		api.POST("/audits", s.auth(), s.submitAudit)
	}
	// 消费者扫码核验与审核：无需登录
	r.GET("/api/public/verify/:token", s.publicVerify)
	r.POST("/api/public/audits", s.publicSubmitAudit)
	r.GET("/api/public/audits", s.publicListAudits)
	r.GET("/api/public/audits/:batchId", s.publicListAudits)
	return r
}

func ok(c *gin.Context, data interface{}) { c.JSON(200, gin.H{"ok": true, "data": data}) }
func fail(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"ok": false, "error": msg})
}

func (s *Server) auth(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			token = c.Query("token")
		}
		s.mu.Lock()
		uid, exists := s.sessions[token]
		s.mu.Unlock()
		if !exists {
			fail(c, 401, "请先登录")
			c.Abort()
			return
		}
		var u db.User
		if err := s.Svc.DB.First(&u, uid).Error; err != nil {
			fail(c, 401, "登录已失效")
			c.Abort()
			return
		}
		if len(roles) > 0 && !service.RoleAllowed(u.Role, roles...) {
			fail(c, 403, "当前角色无权执行该操作")
			c.Abort()
			return
		}
		c.Set("user", u)
		c.Set("token", token)
		c.Next()
	}
}

func currentUser(c *gin.Context) db.User { return c.MustGet("user").(db.User) }
func baseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}

func (s *Server) login(c *gin.Context) {
	var req struct{ Username, Password string }
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	u, err := s.Svc.Login(req.Username, req.Password)
	if err != nil {
		fail(c, 401, err.Error())
		return
	}
	token := uuid.NewString()
	s.mu.Lock()
	s.sessions[token] = u.ID
	s.mu.Unlock()
	ok(c, gin.H{"token": token, "user": u})
}

func (s *Server) register(c *gin.Context) {
	var req struct{ Username, Password, Role, Region, Contact string }
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	u, err := s.Svc.Register(req.Username, req.Password, req.Role, req.Region, req.Contact)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	ok(c, u)
}

func (s *Server) me(c *gin.Context) { ok(c, currentUser(c)) }

func (s *Server) dashboard(c *gin.Context) {
	ok(c, gin.H{"user": currentUser(c), "stats": s.Svc.Stats()})
}

func (s *Server) count(table string) int64 {
	var n int64
	s.Svc.DB.Table(table).Count(&n)
	return n
}

func (s *Server) submitLand(c *gin.Context) {
	var req db.TeaLand
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	land, err := s.Svc.SubmitLandInfo(currentUser(c).ID, req)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	ok(c, land)
}

func (s *Server) listLands(c *gin.Context) {
	var lands []db.TeaLand
	s.Svc.DB.Order("id desc").Find(&lands)
	ok(c, lands)
}

func (s *Server) auditLand(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		fail(c, 400, "参数错误")
		return
	}
	var req struct {
		Status int    `json:"status"`
		Reason string `json:"reason"`
	}
	c.ShouldBindJSON(&req)
	land, err := s.Svc.AuditLandInfoBy(uint(id), req.Status, req.Reason, currentUser(c).Username)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	ok(c, land)
}

func (s *Server) createBatch(c *gin.Context) {
	var req struct {
		LandID      uint    `json:"land_id"`
		PickTime    string  `json:"pick_time"`
		TeaCategory string  `json:"tea_category"`
		EstYield    float64 `json:"est_yield"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	b, err := s.Svc.CreateBatch(currentUser(c).ID, req.LandID, req.PickTime, req.TeaCategory, req.EstYield)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	ok(c, b)
}

func (s *Server) listBatches(c *gin.Context) {
	var list []db.TeaBatch
	s.Svc.DB.Order("created_at desc").Find(&list)
	ok(c, list)
}

func (s *Server) saveTrace(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	u := currentUser(c)
	if err := s.Svc.SaveTraceData(c.Param("stage"), c.Param("batchId"), &u, payload); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ok(c, gin.H{"saved": true, "batch_id": c.Param("batchId"), "stage": c.Param("stage")})
}

func (s *Server) uploadChain(c *gin.Context) {
	var req struct{ BatchID string `json:"batch_id"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	rec, err := s.Svc.UploadHashToChain(req.BatchID, currentUser(c).Username)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	ok(c, rec)
}

func (s *Server) verify(c *gin.Context) {
	res, err := s.Svc.VerifyBatch(c.Param("batchId"), baseURL(c))
	if err != nil {
		fail(c, 404, err.Error())
		return
	}
	ok(c, res)
}

func (s *Server) publicVerify(c *gin.Context) {
	batchID, err := s.Svc.FindBatchByToken(c.Param("token"))
	if err != nil {
		fail(c, 404, err.Error())
		return
	}
	res, err := s.Svc.VerifyBatch(batchID, baseURL(c))
	if err != nil {
		fail(c, 404, err.Error())
		return
	}
	ok(c, res)
}

func (s *Server) qrCode(c *gin.Context) {
	bid := strings.TrimSuffix(c.Param("batchId"), ".png")
	b, err := s.Svc.GetBatch(bid)
	if err != nil {
		fail(c, 404, err.Error())
		return
	}
	url := baseURL(c) + "/trace/" + b.QRToken
	png, err := qrcode.Encode(url, qrcode.Medium, 256)
	if err != nil {
		fail(c, 500, err.Error())
		return
	}
	c.Data(http.StatusOK, "image/png", png)
}

func (s *Server) chainInfo(c *gin.Context) { ok(c, s.Svc.Chain.Snapshot()) }

func (s *Server) stats(c *gin.Context) { ok(c, s.Svc.Stats()) }

func (s *Server) adminUsers(c *gin.Context) { ok(c, s.Svc.ListUsers()) }

func (s *Server) batchStages(c *gin.Context) {
	d, err := s.Svc.GetStages(c.Param("batchId"))
	if err != nil {
		fail(c, 404, err.Error())
		return
	}
	ok(c, d)
}

func (s *Server) submitAudit(c *gin.Context) {
	u := currentUser(c)
	s.handleAudit(c, u.Username, u.Role)
}

func (s *Server) publicSubmitAudit(c *gin.Context) {
	s.handleAudit(c, "", "consumer")
}

func (s *Server) handleAudit(c *gin.Context, reviewer, role string) {
	var req struct {
		BatchID  string `json:"batch_id"`
		Reviewer string `json:"reviewer"`
		Result   string `json:"result"`
		Opinion  string `json:"opinion"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	if reviewer == "" {
		reviewer = req.Reviewer
	}
	item, err := s.Svc.SubmitAudit(req.BatchID, reviewer, role, req.Result, req.Opinion)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	ok(c, item)
}

func (s *Server) publicListAudits(c *gin.Context) {
	ok(c, s.Svc.ListAudits(c.Param("batchId")))
}
