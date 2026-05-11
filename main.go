package main
import ("crypto/tls";"fmt";"os";"time")
func main() {
	if len(os.Args) < 2 { fmt.Fprintln(os.Stderr,"Usage: cert-info <host:port>"); os.Exit(1) }
	target := os.Args[1]
	conn, err := tls.Dial("tcp", target, &tls.Config{InsecureSkipVerify:true})
	if err != nil { fmt.Fprintln(os.Stderr,"Error:", err); os.Exit(1) }
	defer conn.Close()
	certs := conn.ConnectionState().PeerCertificates
	for i, cert := range certs {
		fmt.Printf("Certificate %d:\n", i+1)
		fmt.Printf("  Subject: %s\n", cert.Subject)
		fmt.Printf("  Issuer: %s\n", cert.Issuer)
		fmt.Printf("  Expires: %s\n", cert.NotAfter.Format(time.RFC3339))
		fmt.Printf("  Days left: %d\n", int(time.Until(cert.NotAfter).Hours()/24))
		fmt.Printf("  DNS Names: %v\n", cert.DNSNames)
	}
}
